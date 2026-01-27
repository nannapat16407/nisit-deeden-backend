package responses

import (
	"time"

	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/domain/models"
)

// AuthResponse represents the authentication response with JWT
type AuthResponse struct {
	Token     string      `json:"token"`
	ExpiresAt time.Time   `json:"expires_at"`
	User      models.User `json:"user"`
}

// UserInfo represents user information in responses
type UserInfo struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	Name      string    `json:"name"`
	Role      string    `json:"role"`
	Provider  string    `json:"provider"`
	IsOAuth   bool      `json:"is_oauth"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// MeResponse represents the /me endpoint response
type MeResponse struct {
	Authenticated bool      `json:"authenticated"`
	User          *UserInfo `json:"user,omitempty"`
}

// LogoutResponse represents the logout response
type LogoutResponse struct {
	Message string `json:"message"`
}

// GoogleAuthURLResponse represents the Google OAuth URL response
type GoogleAuthURLResponse struct {
	URL string `json:"url"`
}
