package rest

import (
	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/configs"
	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/domain/responses"
	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/domain/usecases"
	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/middlewares"
	"github.com/gofiber/fiber/v2"
)

type AuthHandler interface {
	Login(c *fiber.Ctx) error
	Callback(c *fiber.Ctx) error
	Logout(c *fiber.Ctx) error
	GetUserInfo(c *fiber.Ctx) error
}

type authHandler struct {
	authUseCase usecases.AuthUseCase
	config      *configs.Config
	encryptor   *middlewares.CookieEncryptor
}

func ProvideAuthHandler(
	authUseCase usecases.AuthUseCase,
	config *configs.Config,
) AuthHandler {
	encryptor := middlewares.NewCookieEncryptor(config.JWTSecret)

	return &authHandler{
		authUseCase: authUseCase,
		config:      config,
		encryptor:   encryptor,
	}
}

// Login initiates Google OAuth flow
// GET /api/auth/google
func (h *authHandler) Login(c *fiber.Ctx) error {
	// Generate secure random state
	state, err := middlewares.GenerateState()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Internal Server Error",
			"message": "Failed to generate state",
		})
	}

	// Set encrypted state cookie
	if err := middlewares.SetStateCookie(c, state, h.encryptor); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Internal Server Error",
			"message": "Failed to set state cookie",
		})
	}

	// Generate Google OAuth URL
	authURL := h.authUseCase.GetGoogleAuthURL(state)

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "OK",
		"message": "Redirect to Google OAuth",
		"result": responses.GoogleAuthURLResponse{
			URL: authURL,
		},
	})
}

// Callback handles Google OAuth callback
// Callback handles Google OAuth callback
// GET /api/auth/google/callback
func (h *authHandler) Callback(c *fiber.Ctx) error {
	// Get code and state from query params
	code := c.Query("code")
	stateFromQuery := c.Query("state")

	if code == "" || stateFromQuery == "" {
		// Redirect to frontend with error
		return c.Redirect(h.config.FrontendURL+"/login?error=missing_params", fiber.StatusTemporaryRedirect)
	}

	// Verify state from cookie
	stateFromCookie, err := middlewares.GetStateCookie(c, h.encryptor)
	if err != nil || stateFromCookie != stateFromQuery {
		middlewares.ClearStateCookie(c)
		// Redirect to frontend with error
		return c.Redirect(h.config.FrontendURL+"/login?error=invalid_state", fiber.StatusTemporaryRedirect)
	}

	// Clear state cookie after verification
	middlewares.ClearStateCookie(c)

	// Handle Google callback
	authResponse, err := h.authUseCase.HandleGoogleCallback(c.Context(), code)
	if err != nil {
		// Log the actual error for debugging
		println("❌ OAuth callback failed:", err.Error())
		// Redirect to frontend with error
		return c.Redirect(h.config.FrontendURL+"/login?error=auth_failed", fiber.StatusTemporaryRedirect)
	}

	// Set encrypted auth cookie
	if err := middlewares.SetAuthCookie(c, authResponse.Token, h.encryptor); err != nil {
		// Redirect to frontend with error
		return c.Redirect(h.config.FrontendURL+"/login?error=cookie_failed", fiber.StatusTemporaryRedirect)
	}

	// Redirect to frontend callback page with success
	return c.Redirect(h.config.FrontendURL+"/callback?code="+code+"&state="+stateFromQuery, fiber.StatusTemporaryRedirect)
}

// Logout clears the authentication cookie
// POST /api/auth/logout or GET /api/auth/logout
func (h *authHandler) Logout(c *fiber.Ctx) error {
	middlewares.ClearAuthCookie(c)

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "OK",
		"message": "Successfully logged out",
		"result": responses.LogoutResponse{
			Message: "Logged out successfully",
		},
	})
}

// GetUserInfo returns current user info if authenticated
// GET /api/auth/me
func (h *authHandler) GetUserInfo(c *fiber.Ctx) error {
	// Get user from context (set by OptionalAuthMiddleware)
	user := c.Locals("user")

	if user == nil {
		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"status":  "OK",
			"message": "Not authenticated",
			"result": responses.MeResponse{
				Authenticated: false,
				User:          nil,
			},
		})
	}

	// Type assert to JWTClaims
	claims, ok := user.(*middlewares.JWTClaims)
	if !ok {
		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"status":  "OK",
			"message": "Not authenticated",
			"result": responses.MeResponse{
				Authenticated: false,
				User:          nil,
			},
		})
	}

	// Get full user info from database
	userInfo, err := h.authUseCase.GetUserInfo(c.Context(), claims.UserID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Internal Server Error",
			"message": "Failed to get user info",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "OK",
		"message": "User authenticated",
		"result": responses.MeResponse{
			Authenticated: true,
			User:          userInfo,
		},
	})
}
