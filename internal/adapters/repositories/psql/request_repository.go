package psql

import (
    "context"
    "time"
    "github.com/google/uuid"
    "gorm.io/gorm"
	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/domain/models"
)

type RequestRepository struct {
    db *gorm.DB
}

func ProvideRequestRepository(db *gorm.DB) *RequestRepository {
    return &RequestRepository{db: db}
}

// GetByID
func (r *RequestRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Request, error) {
    var request models.Request
    err := r.db.WithContext(ctx).
        Preload("Owner").
        Preload("Owner.Role").
        Preload("Award").
        Where("request_id = ?", id).
        First(&request).Error
    return &request, err
}

// UpdateStatusWithLog
func (r *RequestRepository) UpdateStatusWithLog(ctx context.Context, requestID uuid.UUID, nextStatus models.RequestStatus, approverID uuid.UUID) error {
    return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
        if err := tx.Model(&models.Request{}).
            Where("request_id = ?", requestID).
            Update("status", nextStatus).Error; err != nil {
            return err
        }

        log := models.ApproveLog{
            ApproveID:  uuid.New(),
            ApproverID: approverID,
            RequestID:  requestID,
            Status:     nextStatus,
            Time:       time.Now(),
        }
        return tx.Create(&log).Error
    })
}

// GetByFacultyID
func (r *RequestRepository) GetByFacultyID(ctx context.Context, facultyID int, status models.RequestStatus) ([]*models.Request, error) {
    var requests []*models.Request
    
    err := r.db.WithContext(ctx).
        Preload("Owner").
        Preload("Award").
        Joins("JOIN \"User\" ON \"Request\".request_owner = \"User\".user_id").
        Joins("JOIN \"Department\" ON \"User\".ref_id = CAST(\"Department\".department_id AS TEXT)").
        Where("\"Department\".faculty_id = ? AND \"Request\".status = ?", facultyID, status).
        Find(&requests).Error
        
    return requests, err
}