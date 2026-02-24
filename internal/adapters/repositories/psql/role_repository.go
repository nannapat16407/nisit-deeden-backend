package psql

import (
    "context"

    "github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/domain/models"
    "github.com/google/uuid"
    "gorm.io/gorm"
)

type RoleRepository struct {
    db *gorm.DB
}

func ProvideRoleRepository(db *gorm.DB) *RoleRepository {
    return &RoleRepository{db: db}
}

func (r *RoleRepository) FindByID(ctx context.Context, refType models.RefType, refID string, roleID uuid.UUID) (*models.Role, error) {
    var role models.Role
    err := r.db.WithContext(ctx).
        Where("ref_type = ? AND ref_id = ? AND role_id = ?", refType, refID, roleID).
        First(&role).Error
    return &role, err
}

func (r *RoleRepository) FindByName(ctx context.Context, name string) (*models.Role, error) {
    var role models.Role
    err := r.db.WithContext(ctx).Where("role_name = ?", name).First(&role).Error
    return &role, err
}

func (r *RoleRepository) FindAll(ctx context.Context) ([]*models.Role, error) {
    var roles []*models.Role
    err := r.db.WithContext(ctx).Find(&roles).Error
    return roles, err
}

func (r *RoleRepository) Create(ctx context.Context, role *models.Role) error {
    return r.db.WithContext(ctx).Create(role).Error
}

func (r *RoleRepository) Update(ctx context.Context, refType models.RefType, refID string, roleID uuid.UUID, role *models.Role) error {
    return r.db.WithContext(ctx).
        Model(&models.Role{}).
        Where("ref_type = ? AND ref_id = ? AND role_id = ?", refType, refID, roleID).
        Updates(role).Error
}

func (r *RoleRepository) Delete(ctx context.Context, refType models.RefType, refID string, roleID uuid.UUID) error {
    return r.db.WithContext(ctx).
        Where("ref_type = ? AND ref_id = ? AND role_id = ?", refType, refID, roleID).
        Delete(&models.Role{}).Error
}