package repositories

import (
	"context"

	"github.com/nannapat16407/nisit-deeden-backend/domain/models"
	"github.com/google/uuid"
)

type RequestRepository interface {
	GetByID(ctx context.Context, id uuid.UUID) (*models.Request, error)
	UpdateStatusWithLog(ctx context.Context, requestID uuid.UUID, newStatus models.RequestStatus, approverID uuid.UUID, comment string) error
	GetByFacultyID(ctx context.Context, facultyID int, status models.RequestStatus) ([]*models.Request, error)
	GetRequestHistory(ctx context.Context, requestID uuid.UUID, ownerID uuid.UUID) (*models.Request, error)
	UpdateStatusWithNewAttachment(ctx context.Context, requestID uuid.UUID, status models.RequestStatus, userID uuid.UUID, comment string, newAttachment *models.Attachment) error
	FindByStatusAndCampus(ctx context.Context, status models.RequestStatus, campusID int) ([]*models.Request, error)
	UpdateAwardWithLog(ctx context.Context, requestID uuid.UUID, newAwardID uuid.UUID, actorID uuid.UUID, comment string) error
	CheckStudentAppliedInPeriod(ctx context.Context, userID uuid.UUID, periodID uuid.UUID) (bool, error)
	BulkUpdateStatus(ctx context.Context, approveIDs []uuid.UUID, rejectIDs []uuid.UUID, approveStatus models.RequestStatus, rejectStatus models.RequestStatus, userID uuid.UUID, comment string, campusID int) error
	FindRequestByID(ctx context.Context, requestID uuid.UUID) (*models.Request, error)
	UpdateResubmitRequest(ctx context.Context, requestID uuid.UUID, attachments []models.Attachment, userID uuid.UUID) error
	UpdateStatusByPeriod(ctx context.Context, periodID uuid.UUID, fromStatus string, toStatus string) error
	UpdatePresidentStatusByPeriod(ctx context.Context, periodID uuid.UUID, fromStatus string, toStatus string, approverID uuid.UUID, comment string) error
	GetByRefIDPrefix(ctx context.Context, refIDPrefix string, status models.RequestStatus) ([]*models.Request, error)
	GetRequestsByCampus(ctx context.Context, campusID int) ([]*models.Request, error)
}