package rest

import (
	"log"
	"net/url"
	"strings"

	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/configs"
	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/domain/requests"
	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/domain/usecases"
	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/middlewares"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type AuthHandler struct {
	authUseCase *usecases.AuthUseCase
	config      *configs.Config
	encryptor   *middlewares.CookieEncryptor
}

func ProvideAuthHandler(
	authUseCase *usecases.AuthUseCase,
	config *configs.Config,
) *AuthHandler {
	encryptor := middlewares.NewCookieEncryptor(config.JWTSecret)

	return &AuthHandler{
		authUseCase: authUseCase,
		config:      config,
		encryptor:   encryptor,
	}
}

// GET /auth/google
// State is passed encrypted in the URL (not cookie) so callback works when it hits ngrok (different domain).
func (h *AuthHandler) Login(c *fiber.Ctx) error {
	stateRaw, err := middlewares.GenerateState()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to generate state"})
	}

	stateEncrypted, err := h.encryptor.Encrypt(stateRaw)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to encrypt state"})
	}

	authURL := h.authUseCase.GetGoogleAuthURL(stateEncrypted)
	return c.Redirect(authURL, 302)
}

// GET /auth/google/callback
// State is validated from query param (encrypted), not cookie, so callback works when it hits ngrok.
func (h *AuthHandler) Callback(c *fiber.Ctx) error {
	log.Printf("[Callback] HIT — hasCode=%t state_len=%d", c.Query("code") != "", len(c.Query("state")))

	code := c.Query("code")
	stateFromQuery := c.Query("state")

	if code == "" || stateFromQuery == "" {
		log.Printf("[Callback] FAIL missing params — code=%t state=%t", code == "", stateFromQuery == "")
		return c.Redirect(h.config.FrontendURL + "/login?error=missing_params")
	}

	stateDecrypted, err := h.encryptor.Decrypt(stateFromQuery)
	if err != nil {
		log.Printf("[Callback] FAIL decrypt state: %v", err)
		return c.Redirect(h.config.FrontendURL + "/login?error=invalid_state")
	}
	_ = stateDecrypted

	authResponse, err := h.authUseCase.HandleGoogleCallback(c.Context(), code)
	if err != nil {
		log.Printf("[Callback] FAIL HandleGoogleCallback: %v", err)
		return c.Redirect(h.config.FrontendURL + "/login?error=auth_failed")
	}
	log.Printf("[Callback] OK — got JWT (len=%d)", len(authResponse.Token))

	encrypted, err := h.encryptor.Encrypt(authResponse.Token)
	if err != nil {
		log.Printf("[Callback] FAIL encrypt token: %v", err)
		return c.Redirect(h.config.FrontendURL + "/login?error=token_encrypt_failed")
	}

	redirectURL := h.config.FrontendURL + "/api/auth/session?token=" + url.QueryEscape(encrypted)
	log.Printf("[Callback] Redirecting to SetSession: %s", redirectURL[:min(len(redirectURL), 120)])
	return c.Redirect(redirectURL)
}

// GET /auth/session — bridge endpoint: receives encrypted JWT via query param,
// sets HttpOnly cookie on the frontend domain (kuis-award.local), then redirects.
// Secure is set from FRONTEND_URL (https → true) so HTTP frontends get a non-Secure cookie.
func (h *AuthHandler) SetSession(c *fiber.Ctx) error {
	log.Printf("[SetSession] HIT — token_len=%d host=%s protocol=%s", len(c.Query("token")), c.Hostname(), c.Protocol())

	encrypted := c.Query("token")
	if encrypted == "" {
		log.Printf("[SetSession] FAIL missing token")
		return c.Redirect(h.config.FrontendURL + "/login?error=missing_token")
	}

	token, err := h.encryptor.Decrypt(encrypted)
	if err != nil {
		log.Printf("[SetSession] FAIL decrypt: %v", err)
		return c.Redirect(h.config.FrontendURL + "/login?error=invalid_token")
	}
	log.Printf("[SetSession] Token decrypted OK (len=%d)", len(token))

	reEncrypted, err := h.encryptor.Encrypt(token)
	if err != nil {
		log.Printf("[SetSession] FAIL re-encrypt: %v", err)
		return c.Redirect(h.config.FrontendURL + "/login?error=cookie_failed")
	}

	isSecure := strings.HasPrefix(strings.ToLower(h.config.FrontendURL), "https://")
	log.Printf("[SetSession] Setting pf_auth cookie — Secure=%t SameSite=Lax value_len=%d", isSecure, len(reEncrypted))
	c.Cookie(&fiber.Cookie{
		Name:     "pf_auth",
		Value:    reEncrypted,
		Path:     "/",
		MaxAge:   7 * 24 * 60 * 60,
		HTTPOnly: true,
		Secure:   isSecure,
		SameSite: "Lax",
	})

	redirectTo := h.config.FrontendURL + "/callback?status=success"
	log.Printf("[SetSession] Redirecting to: %s", redirectTo)
	return c.Redirect(redirectTo)
}

// GET /auth/me
func (h *AuthHandler) GetUserInfo(c *fiber.Ctx) error {
	userLocals := c.Locals("user")
	if userLocals == nil {
		return c.JSON(fiber.Map{"authenticated": false})
	}

	claims, ok := userLocals.(*middlewares.JWTClaims)
	if !ok {
		return c.JSON(fiber.Map{"authenticated": false})
	}

	userID, err := uuid.Parse(claims.UserID)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid user ID format"})
	}

	userInfo, err := h.authUseCase.GetUserInfo(c.Context(), userID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "User not found in database"})
	}

	return c.JSON(fiber.Map{
		"authenticated": true,
		"user":          userInfo,
	})
}

// POST /auth/logout
func (h *AuthHandler) Logout(c *fiber.Ctx) error {
	middlewares.ClearAuthCookie(c)
	return c.JSON(fiber.Map{"message": "Logged out successfully"})
}

// POST /auth/register
func (h *AuthHandler) Register(c *fiber.Ctx) error {
	var req requests.RegisterStudentRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "ข้อมูลไม่ถูกต้อง"})
	}

	user, err := h.authUseCase.RegisterStudent(c.UserContext(), req)
	if err != nil {
		if err.Error() == "user with this student id or email already exists" {
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": err.Error()})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "ลงทะเบียนสำเร็จ",
		"data":    user,
	})
}