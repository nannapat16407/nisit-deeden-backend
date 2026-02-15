package repositories

import (
	"context"
	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/domain/models"
	"github.com/google/uuid"
)

type UserRepository interface {
	Create(ctx context.Context, user *models.User) error
	Update(ctx context.Context, user *models.User) error
	FindByEmail(ctx context.Context, email string) (*models.User, error)	
	// Admin Methods
	AdminGetAllUsers(ctx context.Context) ([]models.User, error)
	AdminGetUserByID(ctx context.Context, id uuid.UUID) (*models.User, error)
	AdminUpdateUser(ctx context.Context, user *models.User) error
	AdminDeleteUser(ctx context.Context, id uuid.UUID) error

	GetCampusIDByUserID(ctx context.Context, userID uuid.UUID) (int, error)
}