package usecases

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/configs"
	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/domain/repositories"
	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/domain/requests"
	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/domain/responses"
	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/internal/infrastructure/db/dbmodel"
	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/middlewares"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

type AuthUseCase interface {
	GetGoogleAuthURL(state string) string
	HandleGoogleCallback(ctx context.Context, code string) (*responses.AuthResponse, error)
	GetUserInfo(ctx context.Context, userID string) (*responses.UserInfo, error)
	GenerateJWTForUser(userID, email, name, role, provider string) (string, time.Time, error)
}

type authUseCase struct {
	config        *configs.Config
	userRepo      repositories.UserRepository
	oauthConfig   *oauth2.Config
	jwtExpiration time.Duration
}

func ProvideAuthUseCase(
	config *configs.Config,
	userRepo repositories.UserRepository,
) AuthUseCase {
	// Parse JWT expiration duration
	jwtExpiration := 7 * 24 * time.Hour // Default 7 days
	if config.JWTExpiration != "" {
		if duration, err := time.ParseDuration(config.JWTExpiration); err == nil {
			jwtExpiration = duration
		}
	}

	// Configure Google OAuth2
	oauthConfig := &oauth2.Config{
		ClientID:     config.GoogleOAuth.ClientID,
		ClientSecret: config.GoogleOAuth.ClientSecret,
		RedirectURL:  config.GoogleOAuth.RedirectURL,
		Scopes: []string{
			"https://www.googleapis.com/auth/userinfo.email",
			"https://www.googleapis.com/auth/userinfo.profile",
		},
		Endpoint: google.Endpoint,
	}

	return &authUseCase{
		config:        config,
		userRepo:      userRepo,
		oauthConfig:   oauthConfig,
		jwtExpiration: jwtExpiration,
	}
}

// GetGoogleAuthURL generates the Google OAuth authorization URL
func (u *authUseCase) GetGoogleAuthURL(state string) string {
	return u.oauthConfig.AuthCodeURL(state, oauth2.AccessTypeOffline)
}

// HandleGoogleCallback handles the OAuth callback and creates/logs in the user
func (u *authUseCase) HandleGoogleCallback(ctx context.Context, code string) (*responses.AuthResponse, error) {
	// Exchange code for token
	token, err := u.oauthConfig.Exchange(ctx, code)
	if err != nil {
		return nil, fmt.Errorf("failed to exchange code: %w", err)
	}

	// Fetch user info from Google
	googleUser, err := u.fetchGoogleUserInfo(ctx, token)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch user info: %w", err)
	}

	// Check if user exists by Google ID
	existingUser, err := u.userRepo.GetUserByGoogleId(ctx, googleUser.ID)
	if err == nil {
		// User exists, generate JWT
		return u.buildAuthResponse(existingUser.ID.String(), existingUser.Email, existingUser.Name, existingUser.Role, "google", existingUser.CreatedAt.Time, existingUser.UpdatedAt.Time)
	}

	// Check if user exists by email (might be a local account)
	userByEmail, err := u.userRepo.GetUserByEmail(ctx, googleUser.Email)
	if err == nil {
		// User exists with same email but no Google ID - link accounts
		var userUUID pgtype.UUID
		if err := userUUID.Scan(userByEmail.ID); err != nil {
			return nil, fmt.Errorf("failed to parse user UUID: %w", err)
		}

		googleIDStr := googleUser.ID
		providerStr := "google"
		isOAuthBool := true
		linkErr := u.userRepo.UpdateUserGoogleId(ctx, dbmodel.UpdateUserGoogleIdParams{
			ID:          userUUID,
			GoogleID:    &googleIDStr,
			Provider:    &providerStr,
			IsOauthUser: &isOAuthBool,
		})
		if linkErr != nil {
			return nil, fmt.Errorf("failed to link accounts: %w", linkErr)
		}

		return u.buildAuthResponse(userByEmail.ID.String(), userByEmail.Email, userByEmail.Name, userByEmail.Role, "google", userByEmail.CreatedAt.Time, userByEmail.UpdatedAt.Time)
	}

	// Create new OAuth user
	googleID := googleUser.ID
	provider := "google"
	isOAuth := true
	newUser, err := u.userRepo.CreateOAuthUser(ctx, dbmodel.CreateOAuthUserParams{
		Email:       googleUser.Email,
		Name:        googleUser.Name,
		Role:        "user",
		GoogleID:    &googleID,
		Provider:    &provider,
		IsOauthUser: &isOAuth,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	return u.buildAuthResponse(newUser.ID.String(), newUser.Email, newUser.Name, newUser.Role, "google", newUser.CreatedAt.Time, newUser.UpdatedAt.Time)
}

// GetUserInfo retrieves user information by ID
func (u *authUseCase) GetUserInfo(ctx context.Context, userID string) (*responses.UserInfo, error) {
	user, err := u.userRepo.GetUserByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	provider := "local"
	if user.Provider != nil {
		provider = *user.Provider
	}

	isOAuth := false
	if user.IsOauthUser != nil {
		isOAuth = *user.IsOauthUser
	}

	return &responses.UserInfo{
		ID:        user.ID.String(),
		Email:     user.Email,
		Name:      user.Name,
		Role:      user.Role,
		Provider:  provider,
		IsOAuth:   isOAuth,
		CreatedAt: user.CreatedAt.Time,
		UpdatedAt: user.UpdatedAt.Time,
	}, nil
}

// GenerateJWTForUser generates a JWT token for a user
func (u *authUseCase) GenerateJWTForUser(userID, email, name, role, provider string) (string, time.Time, error) {
	token, err := middlewares.GenerateJWT(
		userID,
		email,
		name,
		role,
		provider,
		u.config.JWTSecret,
		u.config.JWTIssuer,
		u.jwtExpiration,
	)
	if err != nil {
		return "", time.Time{}, err
	}

	expiresAt := time.Now().Add(u.jwtExpiration)
	return token, expiresAt, nil
}

// fetchGoogleUserInfo fetches user information from Google API
func (u *authUseCase) fetchGoogleUserInfo(ctx context.Context, token *oauth2.Token) (*requests.GoogleUserInfo, error) {
	client := u.oauthConfig.Client(ctx, token)
	resp, err := client.Get("https://www.googleapis.com/oauth2/v2/userinfo")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to get user info: status %d", resp.StatusCode)
	}

	var userInfo requests.GoogleUserInfo
	if err := json.NewDecoder(resp.Body).Decode(&userInfo); err != nil {
		return nil, err
	}

	return &userInfo, nil
}

// buildAuthResponse builds the authentication response
func (u *authUseCase) buildAuthResponse(id, email, name, role, provider string, createdAt, updatedAt time.Time) (*responses.AuthResponse, error) {
	// Generate UUID from string if needed
	userID := id
	if _, err := uuid.Parse(id); err != nil {
		// If it's not a valid UUID string, use as is
		userID = id
	}

	token, expiresAt, err := u.GenerateJWTForUser(userID, email, name, role, provider)
	if err != nil {
		return nil, fmt.Errorf("failed to generate JWT: %w", err)
	}

	return &responses.AuthResponse{
		Token:     token,
		ExpiresAt: expiresAt,
		User: responses.UserInfo{
			ID:        userID,
			Email:     email,
			Name:      name,
			Role:      role,
			Provider:  provider,
			IsOAuth:   provider != "local",
			CreatedAt: createdAt,
			UpdatedAt: updatedAt,
		},
	}, nil
}
