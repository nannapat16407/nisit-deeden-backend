package usecases

import (
	"context"

	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/domain/models"
	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/domain/requests"
	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/internal/adapters/repositories/psql"
	"github.com/google/uuid"
)

type UserUseCase struct {
    repo *psql.UserRepository
}

func ProvideUserUseCase(repo *psql.UserRepository) *UserUseCase {
    return &UserUseCase{repo: repo}
}

func (u *UserUseCase) AdminCreateUser(ctx context.Context, req requests.CreateUserRequest) error {
    newUser := &models.User{
        Fname:                  req.Fname,
        Lname:                  req.Lname,
        Email:                  req.Email,
        AssociatedDepartmentID: req.AssociatedDepartmentID,
        RoleID:                 req.RoleID,
        AuthProvider:           req.AuthProvider,
    }

    return u.repo.Create(ctx, newUser)
}

func (u *UserUseCase) AdminGetAllUsers(ctx context.Context) ([]models.User, error) {
    return u.repo.AdminGetAllUsers(ctx)
}

func (u *UserUseCase) AdminGetUser(ctx context.Context, id uuid.UUID) (*models.User, error) {
    return u.repo.AdminGetUserByID(ctx, id)
}

func (u *UserUseCase) AdminUpdateUser(ctx context.Context, user *models.User) error {
    return u.repo.AdminUpdateUser(ctx, user)
}

func (u *UserUseCase) AdminDeleteUser(ctx context.Context, id uuid.UUID) error {
    return u.repo.AdminDeleteUser(ctx, id)
}


// func (u *UserUseCase) CreateUser(arg psql.CreateUserParams) (psql.CreateUserRow, error) {}

// func (u *UserUseCase) GetUserByID(id string) (psql.GetUserByIDRow, error) {}

// func (u *UserUseCase) GetUserByEmail(email string) (psql.User, error) {}
