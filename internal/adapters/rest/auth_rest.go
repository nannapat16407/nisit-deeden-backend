package rest

import (
	"net/url"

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
func (h *AuthHandler) Login(c *fiber.Ctx) error {
	state, err := middlewares.GenerateState()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to generate state"})
	}

	sameSite := "Lax"
	if h.config.CookieSameSite != "" {
		sameSite = h.config.CookieSameSite
	}
	if err := middlewares.SetStateCookie(c, state, h.encryptor, sameSite); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to set state cookie"})
	}

	authURL := h.authUseCase.GetGoogleAuthURL(state)
	return c.Redirect(authURL, 302)
}

// GET /auth/google/callback
func (h *AuthHandler) Callback(c *fiber.Ctx) error {
	code := c.Query("code")
	stateFromQuery := c.Query("state")

	if code == "" || stateFromQuery == "" {
		return c.Redirect(h.config.FrontendURL+"/login?error=missing_params")
	}

	stateFromCookie, err := middlewares.GetStateCookie(c, h.encryptor)
	if err != nil || stateFromCookie != stateFromQuery {
		middlewares.ClearStateCookie(c)
		return c.Redirect(h.config.FrontendURL+"/login?error=invalid_state")
	}

	middlewares.ClearStateCookie(c)
	authResponse, err := h.authUseCase.HandleGoogleCallback(c.Context(), code)
	if err != nil {
		return c.Redirect(h.config.FrontendURL+"/login?error=auth_failed")
	}

	encrypted, err := h.encryptor.Encrypt(authResponse.Token)
	if err != nil {
		return c.Redirect(h.config.FrontendURL + "/login?error=token_encrypt_failed")
	}

	return c.Redirect(h.config.FrontendURL + "/api/auth/session?token=" + url.QueryEscape(encrypted))
}

// GET /auth/session — bridge endpoint: receives encrypted JWT via query param,
// sets HttpOnly cookie on the frontend domain (kuis-award.local), then redirects.
// The cookie is set without Secure flag since kuis-award.local is HTTP.
func (h *AuthHandler) SetSession(c *fiber.Ctx) error {
	encrypted := c.Query("token")
	if encrypted == "" {
		return c.Redirect(h.config.FrontendURL + "/login?error=missing_token")
	}

	token, err := h.encryptor.Decrypt(encrypted)
	if err != nil {
		return c.Redirect(h.config.FrontendURL + "/login?error=invalid_token")
	}

	reEncrypted, err := h.encryptor.Encrypt(token)
	if err != nil {
		return c.Redirect(h.config.FrontendURL + "/login?error=cookie_failed")
	}

	isSecure := c.Protocol() == "https"
	c.Cookie(&fiber.Cookie{
		Name:     "pf_auth",
		Value:    reEncrypted,
		Path:     "/",
		MaxAge:   7 * 24 * 60 * 60,
		HTTPOnly: true,
		Secure:   isSecure,
		SameSite: "Lax",
	})

	return c.Redirect("/callback?status=success")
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