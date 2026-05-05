package repositories

import (
	"context"

	"github.com/nannapat16407/nisit-deeden-backend/domain/models"
)

type DepartmentRepository interface {
	FindByNameAndFaculty(ctx context.Context, campusID int, facultyName, deptName string) (*models.Department, error)
	CreateDepartment(ctx context.Context, dept models.Department) (models.Department, error)
	FindDepartmentsByFaculty(ctx context.Context, facultyID int) ([]models.Department, error)
	FindDepartmentByID(ctx context.Context, facultyID, deptID int) (*models.Department, error)
	UpdateDepartment(ctx context.Context, dept models.Department) (models.Department, error)
}