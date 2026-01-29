package usecases

import (
	"context"
	"encoding/json"
	"time"

	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/configs"
	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/domain/models"
	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/domain/requests"
	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/domain/responses"
	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/internal/adapters/repositories/psql"
	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/middlewares"
	"github.com/google/uuid"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

type AuthUseCase struct {
	config        *configs.Config
	userRepo      *psql.UserRepository
	oauthConfig   *oauth2.Config
	jwtExpiration time.Duration
}

func ProvideAuthUseCase(config *configs.Config, userRepo *psql.UserRepository) *AuthUseCase {
	jwtExpiration := 7 * 24 * time.Hour
	oauthConfig := &oauth2.Config{
		ClientID:     config.GoogleOAuth.ClientID,
		ClientSecret: config.GoogleOAuth.ClientSecret,
		RedirectURL:  config.GoogleOAuth.RedirectURL,
		Scopes:       []string{"https://www.googleapis.com/auth/userinfo.email", "https://www.googleapis.com/auth/userinfo.profile"},
		Endpoint:     google.Endpoint,
	}

	return &AuthUseCase{
		config:        config,
		userRepo:      userRepo,
		oauthConfig:   oauthConfig,
		jwtExpiration: jwtExpiration,
	}
}

func (u *AuthUseCase) HandleGoogleCallback(ctx context.Context, code string) (*responses.AuthResponse, error) {
	token, err := u.oauthConfig.Exchange(ctx, code)
	if err != nil {
		return nil, err
	}

	googleUser, err := u.fetchGoogleUserInfo(ctx, token)
	if err != nil {
		return nil, err
	}

	user, err := u.userRepo.FindByEmail(ctx, googleUser.Email)
	if err != nil {
		profilePic := googleUser.Picture

		user = &models.User{
			UserID:       uuid.New(),
			Username:     googleUser.Email,
			Password:     "OAUTH_USER",
			Prefix:       "-",
			Fname:        googleUser.GivenName,
			Lname:        googleUser.FamilyName,
			Email:        googleUser.Email,
			DateOfBirth:  time.Now(),
			ProfileURL:   &profilePic,
			AuthProvider: "Google",
			RefType:      models.RefCampus,
			RefID:        "1",
		}

		if err := u.userRepo.Create(ctx, user); err != nil {
			return nil, err
		}
	}

	return u.buildAuthResponse(user)
}

func (u *AuthUseCase) GetUserInfo(ctx context.Context, userID uuid.UUID) (*responses.UserInfo, error) {
	user, err := u.userRepo.AdminGetUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	return u.toResponseUser(user), nil
}

func (u *AuthUseCase) buildAuthResponse(user *models.User) (*responses.AuthResponse, error) {
	jwtToken, _ := middlewares.GenerateJWT(user.UserID.String(), user.Email, user.Fname, "user", user.AuthProvider, u.config.JWTSecret, u.config.JWTIssuer, u.jwtExpiration)

	return &responses.AuthResponse{
		Token:     jwtToken,
		ExpiresAt: time.Now().Add(u.jwtExpiration),
		User:      u.toResponseUser(user),
	}, nil
}

func (u *AuthUseCase) fetchGoogleUserInfo(ctx context.Context, token *oauth2.Token) (*requests.GoogleUserInfo, error) {
	client := u.oauthConfig.Client(ctx, token)
	resp, err := client.Get("https://www.googleapis.com/oauth2/v2/userinfo")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var userInfo requests.GoogleUserInfo
	json.NewDecoder(resp.Body).Decode(&userInfo)
	return &userInfo, nil
}
func (u *AuthUseCase) GetGoogleAuthURL(state string) string {
	return u.oauthConfig.AuthCodeURL(state, oauth2.AccessTypeOffline)
}

func (u *AuthUseCase) toResponseUser(user *models.User) *responses.UserInfo {
	return &responses.UserInfo{
		ID:        user.UserID.String(),
		Email:     user.Email,
		FirstName: user.Fname,
		LastName:  user.Lname,
		Role:      user.Role.RoleName,
		Provider:  user.AuthProvider,
		IsOAuth:   user.AuthProvider == "Google",
		CreatedAt: time.Now(), 
		UpdatedAt: time.Now(),
	}
}
