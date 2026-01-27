package repositories

import (
	"context"

	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/internal/infrastructure/db/dbmodel"
)

type UserRepository interface {
	GetUserByEmail(ctx context.Context, email string) (dbmodel.User, error)
	GetUserByID(ctx context.Context, id string) (dbmodel.GetUserByIDRow, error)
	GetUserByGoogleId(ctx context.Context, googleID string) (dbmodel.GetUserByGoogleIdRow, error)
	CreateUser(ctx context.Context, arg dbmodel.CreateUserParams) (dbmodel.CreateUserRow, error)
	CreateOAuthUser(ctx context.Context, arg dbmodel.CreateOAuthUserParams) (dbmodel.CreateOAuthUserRow, error)
	UpdateUserGoogleId(ctx context.Context, arg dbmodel.UpdateUserGoogleIdParams) error
}
