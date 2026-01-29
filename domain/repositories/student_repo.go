package repositories

import (
	"context"
	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/domain/models"
	"github.com/google/uuid"
)

type StudentRepository interface {
	FindAllActiveAwards(ctx context.Context) ([]*models.Award, error)
	CreateRequest(ctx context.Context, req *models.Request) error
	FindRequestsByOwner(ctx context.Context, userID uuid.UUID) ([]*models.Request, error)
	FindAwardsByCampus(ctx context.Context, campusID int) ([]*models.Award, error)
	GetStudentCampusID(ctx context.Context, deptID int) (int, error)
}