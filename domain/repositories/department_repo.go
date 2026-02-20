package repositories

import (
	"context"

	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/domain/models"
)

type DepartmentRepository interface {
	FindByNameAndFaculty(ctx context.Context, campusID int, facultyName, deptName string) (*models.Department, error)
}