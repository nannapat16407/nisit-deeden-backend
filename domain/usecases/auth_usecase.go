package usecases

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/configs"
	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/domain/models"
	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/domain/repositories"
	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/domain/requests"
	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/domain/responses"
	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/internal/adapters/repositories/psql"
	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/middlewares"
	"github.com/google/uuid"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

type AuthUseCase struct {
	config        *configs.Config
	userRepo      *psql.UserRepository
	oauthConfig   *oauth2.Config
	jwtExpiration time.Duration
	roleRepo      repositories.RoleRepository
	deptRepo      repositories.DepartmentRepository
}

func ProvideAuthUseCase(config *configs.Config, userRepo *psql.UserRepository, roleRepo repositories.RoleRepository, deptRepo repositories.DepartmentRepository) *AuthUseCase {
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
		roleRepo:      roleRepo,
		deptRepo:      deptRepo,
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
	user, err := u.userRepo.GetUserByID(ctx, userID)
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
		Username:  user.Username,
		ID:        user.UserID.String(),
		Email:     user.Email,
		FirstName: user.Fname,
		LastName:  user.Lname,
		Role:      user.Role.RoleName,
		Provider:  user.AuthProvider,
		IsOAuth:   user.AuthProvider == "Google",
		Prefix: user.Prefix,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}

func (u *AuthUseCase) RegisterStudent(ctx context.Context, req requests.RegisterStudentRequest) (*models.User, error) {
    exists, err := u.userRepo.ExistsByUsernameOrEmail(ctx, req.Username, req.Email)
    if err != nil {
        return nil, err
    }
    if exists {
        return nil, errors.New("นิสิตคนนี้หรืออีเมลนี้ถูกใช้งานไปแล้ว")
    }

    role, err := u.roleRepo.FindByName(ctx, "STUDENT")
    if err != nil {
        return nil, errors.New("ไม่พบข้อมูลสิทธิ์การใช้งานสำหรับนิสิต")
    }

    dept, err := u.deptRepo.FindByNameAndFaculty(ctx, req.CampusID, req.FacultyName, req.DepartmentName)
    if err != nil {
        return nil, errors.New("ข้อมูลวิทยาเขต คณะ หรือภาควิชาไม่ถูกต้อง")
    }

    newUser := &models.User{
        UserID:       uuid.New(),
        RefType:      models.RefDepartment,
        RoleID:       role.RoleID,
        RefID:        dept.RefID,
        Username:     req.Username,
        Prefix:       req.Prefix,
        Fname:        req.Fname,
        Lname:        req.Lname,
        Email:        req.Email,
        DateOfBirth:  req.DateOfBirth,
        ProfileURL:   &req.ProfileURL,
        AuthProvider: "GOOGLE",
        Password:     "AUTH_VIA_GOOGLE",
    }

    if err := u.userRepo.Create(ctx, newUser); err != nil {
        return nil, err
    }

    return newUser, nil
}