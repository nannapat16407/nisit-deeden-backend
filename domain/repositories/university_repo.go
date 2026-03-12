package repositories

import (
	"context"

	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/domain/models"
)

type UniversityRepository interface {
	GetCampuses(ctx context.Context) ([]models.Campus, error)
	GetFacultiesByCampus(ctx context.Context, campusID int) ([]models.Faculty, error)
	GetDepartmentsByFaculty(ctx context.Context, facultyID int) ([]models.Department, error)
}