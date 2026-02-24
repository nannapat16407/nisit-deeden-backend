package repositories

import (
    "context"
    "github.com/google/uuid"
    "github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/domain/models"
)

type RoleRepository interface {
    FindByID(ctx context.Context, refType models.RefType, refID string, roleID uuid.UUID) (*models.Role, error)
    FindByName(ctx context.Context, name string) (*models.Role, error)
    FindAll(ctx context.Context) ([]*models.Role, error)
    Create(ctx context.Context, role *models.Role) error
    Update(ctx context.Context, refType models.RefType, refID string, roleID uuid.UUID, role *models.Role) error
    Delete(ctx context.Context, refType models.RefType, refID string, roleID uuid.UUID) error
}