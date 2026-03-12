package repositories

import (
	"context"

	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/domain/models"
	"github.com/google/uuid"
)

type StudentRepository interface {
	FindAllActiveAwards(ctx context.Context) ([]*models.Award, error)
	FindRequestsByOwner(ctx context.Context, userID uuid.UUID) ([]*models.Request, error)
	FindAwardsByCampus(ctx context.Context, campusID int) ([]*models.Award, error)
	GetStudentCampusID(ctx context.Context, deptID int) (int, error)
	CreateRequestWithAttachments(ctx context.Context, req *models.Request, attachments []models.Attachment, refID int) error
	GetDepartmentByRefID(ctx context.Context, refID string) (*models.Department, error)
	ExistsByOwnerAndAward(ctx context.Context, ownerID uuid.UUID, awardID uuid.UUID) (bool, error)
}