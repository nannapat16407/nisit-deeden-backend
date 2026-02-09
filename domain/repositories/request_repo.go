package repositories

import (
	"context"
	
	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/domain/models"
	"github.com/google/uuid"
)

type RequestRepository interface {
	GetByID(ctx context.Context, id uuid.UUID) (*models.Request, error)
	UpdateStatusWithLog(ctx context.Context, requestID uuid.UUID, newStatus models.RequestStatus, approverID uuid.UUID) error
	GetByFacultyID(ctx context.Context, facultyID int, status models.RequestStatus) ([]*models.Request, error)
}