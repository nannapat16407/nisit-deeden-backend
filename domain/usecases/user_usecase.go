package usecases

import (
	"context"

	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/domain/models"
	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/domain/requests"
	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/internal/adapters/repositories/psql"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type UserUseCase struct {
	repo *psql.UserRepository
}

func ProvideUserUseCase(repo *psql.UserRepository) *UserUseCase {
	return &UserUseCase{repo: repo}
}

// CreateUser
func (u *UserUseCase) CreateUser(ctx context.Context, req requests.CreateUserRequest) error {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	newUser := &models.User{
		UserID:      uuid.New(),
		Username:    req.Username,
		Password:    string(hashedPassword),
		Prefix:      req.Prefix,
		Fname:       req.Fname,
		Lname:       req.Lname,
		Email:       req.Email,
		DateOfBirth: req.DateOfBirth,
		RefType:     models.RefType(req.RefType),
		RefID:       req.RefID,
		RoleID:      req.RoleID,
	}

	if req.ProfileURL != "" {
		newUser.ProfileURL = &req.ProfileURL
	}

	return u.repo.Create(ctx, newUser)
}

func (u *UserUseCase) GetAllUsers(ctx context.Context) ([]models.User, error) {
	return u.repo.GetAllUsers(ctx)
}

func (u *UserUseCase) GetUser(ctx context.Context, id uuid.UUID) (*models.User, error) {
	return u.repo.GetUserByID(ctx, id)
}

func (u *UserUseCase) UpdateUser(ctx context.Context, user *models.User) error {
	return u.repo.UpdateUser(ctx, user)
}

func (u *UserUseCase) DeleteUser(ctx context.Context, id uuid.UUID) error {
	return u.repo.DeleteUser(ctx, id)
}