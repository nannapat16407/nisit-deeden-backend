package repositories

import (
	"context"

	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/domain/models"
)

type FacultyRepository interface {
	CreateFaculty(ctx context.Context, faculty models.Faculty) (models.Faculty, error)
	FindFacultiesByCampusID(ctx context.Context, campusID int) ([]models.Faculty, error)
	FindFacultyByID(ctx context.Context, campusID int, facultyID int) (*models.Faculty, error)
	UpdateFaculty(ctx context.Context, campusID, facultyID int, updates map[string]interface{}) error
}