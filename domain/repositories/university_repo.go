package repositories

import (
	"context"

	"github.com/nannapat16407/nisit-deeden-backend/domain/models"
)

type UniversityRepository interface {
	GetCampuses(ctx context.Context) ([]models.Campus, error)
	GetFacultiesByCampus(ctx context.Context, campusID int) ([]models.Faculty, error)
	GetDepartmentsByFaculty(ctx context.Context, facultyID int) ([]models.Department, error)
}