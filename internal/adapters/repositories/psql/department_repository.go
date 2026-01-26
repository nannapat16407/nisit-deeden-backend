package psql

import (
	"context"

	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/domain/models"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type DepartmentRepository struct {
	db *gorm.DB
}

func ProvideDepartmentRepository(db *gorm.DB) *DepartmentRepository {
	return &DepartmentRepository{
		db: db,
	}
}

// Create Department
func (r *DepartmentRepository) Create(ctx context.Context, dept *models.Department) error {
	return r.db.WithContext(ctx).Create(dept).Error
}

// GetAll Departments
func (r *DepartmentRepository) GetAll(ctx context.Context) ([]models.Department, error) {
	var depts []models.Department
	err := r.db.WithContext(ctx).Order("department_name asc").Find(&depts).Error
	return depts, err
}

// Get Department by Department ID
func (r *DepartmentRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Department, error) {
	var dept models.Department
	err := r.db.WithContext(ctx).First(&dept, "department_id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &dept, nil
}

// Update Department
func (r *DepartmentRepository) Update(ctx context.Context, dept *models.Department) error {
	return r.db.WithContext(ctx).Save(dept).Error
}

// Delete Department
func (r *DepartmentRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&models.Department{}, "department_id = ?", id).Error
}

// CreateRole In Department
func (r *DepartmentRepository) CreateRole(ctx context.Context, role *models.DepartmentRole) error {
	return r.db.WithContext(ctx).Create(role).Error
}

// GetRolesByDepartmentID
func (r *DepartmentRepository) GetRolesByDepartment(ctx context.Context, deptID uuid.UUID) ([]models.DepartmentRole, error) {
	var roles []models.DepartmentRole
	err := r.db.WithContext(ctx).Where("department_id = ?", deptID).Find(&roles).Error
	return roles, err
}

// GetAllRoles
func (r *DepartmentRepository) GetAllRoles(ctx context.Context) ([]models.DepartmentRole, error) {
	var roles []models.DepartmentRole
	err := r.db.WithContext(ctx).Find(&roles).Error
	return roles, err
}