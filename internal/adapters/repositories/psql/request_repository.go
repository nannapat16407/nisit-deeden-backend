package psql

import (
	"context"
	"time"

	"github.com/nannapat16407/nisit-deeden-backend/domain/models"
	"github.com/google/uuid"
	"gorm.io/gorm"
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
func (r *RequestRepository) UpdateStatusWithLog(ctx context.Context, requestID uuid.UUID, nextStatus models.RequestStatus, approverID uuid.UUID, comment string) error {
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
			Comment:    comment,
			Time:       time.Now(),
		}
		return tx.Create(&log).Error
	})
}

func (r *RequestRepository) UpdateStatusWithNewAttachment(
	ctx context.Context,
	requestID uuid.UUID,
	status models.RequestStatus,
	userID uuid.UUID,
	comment string,
	newAttachment *models.Attachment,
) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&models.Request{}).
			Where("request_id = ?", requestID).
			Update("status", status).Error; err != nil {
			return err
		}

		if newAttachment != nil {
			if err := tx.Create(newAttachment).Error; err != nil {
				return err
			}
		}

		log := models.ApproveLog{
			ApproveID:  uuid.New(),
			ApproverID: userID,
			RequestID:  requestID,
			Status:     status,
			Comment:    comment,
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
		Preload("Award.Period").
		Preload("Campus").
		Where("\"Request\".status = ?", status).
		Joins("JOIN \"User\" ON \"User\".user_id = \"Request\".request_owner").
		Joins("JOIN \"Department\" ON \"Department\".department_id = CAST(\"User\".ref_id AS BIGINT)").
		Where("\"Department\".faculty_id = ?", facultyID).
		Find(&requests).Error

	return requests, err
}

func (r *RequestRepository) GetRequestHistory(ctx context.Context, requestID uuid.UUID, ownerID uuid.UUID) (*models.Request, error) {
	var request models.Request

	err := r.db.WithContext(ctx).
		Preload("Campus").
		Preload("Owner").
		Preload("Award").
		Preload("Award.Period").
		Preload("Attachments").
		Preload("Logs", func(db *gorm.DB) *gorm.DB {
			return db.Order("time ASC")
		}).
		Preload("Logs.Approver").
		Where("request_id = ? AND request_owner = ?", requestID, ownerID).
		First(&request).Error

	return &request, err
}

func (r *RequestRepository) FindByStatusAndCampus(ctx context.Context, status models.RequestStatus, campusID int) ([]*models.Request, error) {
	var requests []*models.Request

	err := r.db.WithContext(ctx).
		Preload("Owner").
		Preload("Award").
		Preload("Award.Period").
		Preload("Attachments").
		Where("status = ? AND campus_id = ?", status, campusID).
		Order("created_at ASC").
		Find(&requests).Error

	return requests, err
}

func (r *RequestRepository) UpdateAwardWithLog(ctx context.Context, requestID uuid.UUID, newAwardID uuid.UUID, actorID uuid.UUID, comment string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&models.Request{}).
			Where("request_id = ?", requestID).
			Update("award_id", newAwardID).Error; err != nil {
			return err
		}

		log := models.ApproveLog{
			ApproveID:  uuid.New(),
			ApproverID: actorID,
			RequestID:  requestID,
			Status:     models.StatusPendingSD,
			Comment:    comment,
			Time:       time.Now(),
		}

		return tx.Create(log).Error
	})
}

func (r *RequestRepository) CheckStudentAppliedInPeriod(ctx context.Context, userID uuid.UUID, periodID uuid.UUID) (bool, error) {
    var count int64
    
    rejectedStatuses := []string{
        "REJECTED_BY_HEAD", 
        "REJECTED_BY_VICEDEAN", 
        "REJECTED_BY_DEAN",
		"REJECTED_BY_COMMITTEE",
    }

    err := r.db.WithContext(ctx).Table("\"Request\"").
        Joins("JOIN \"Award\" ON \"Award\".award_id = \"Request\".award_id").
        Where("\"Request\".request_owner = ? AND \"Award\".period_id = ?", userID, periodID).
        Where("\"Request\".status NOT IN (?)", rejectedStatuses).
        Count(&count).Error

    if err != nil {
        return false, err
    }

    return count > 0, nil
}

func (r *RequestRepository) BulkUpdateStatus(
	ctx context.Context,
	approveIDs []uuid.UUID,
	rejectIDs []uuid.UUID,
	approveStatus models.RequestStatus,
	rejectStatus models.RequestStatus,
	userID uuid.UUID,
	comment string,
	campusID int,
) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if len(approveIDs) > 0 {
			if err := tx.Model(&models.Request{}).
				Where("request_id IN ? AND campus_id = ?", approveIDs, campusID).
				Update("status", approveStatus).Error; err != nil {
				return err
			}
			for _, id := range approveIDs {
				if err := r.createLog(tx, id, approveStatus, userID, comment); err != nil {
					return err
				}
			}
		}

		if len(rejectIDs) > 0 {
			if err := tx.Model(&models.Request{}).
				Where("request_id IN ? AND campus_id = ?", rejectIDs, campusID).
				Update("status", rejectStatus).Error; err != nil {
				return err
			}
			for _, id := range rejectIDs {
				if err := r.createLog(tx, id, rejectStatus, userID, comment); err != nil {
					return err
				}
			}
		}
		return nil
	})
}

func (r *RequestRepository) createLog(tx *gorm.DB, requestID uuid.UUID, status models.RequestStatus, actorID uuid.UUID, comment string) error {
	return tx.Create(&models.ApproveLog{
		ApproveID:  uuid.New(),
		RequestID:  requestID,
		ApproverID: actorID,
		Status:     status,
		Comment:    comment,
		Time:       time.Now(),
	}).Error
}

func (r *RequestRepository) FindRequestByID(ctx context.Context, id uuid.UUID) (*models.Request, error) {
	var request models.Request
	err := r.db.WithContext(ctx).
		Preload("Owner").
		Preload("Award").
		Preload("Award.Period").
		Preload("Attachments").
        Preload("Logs.Approver").
		Where("request_id = ?", id).
		First(&request).Error
	return &request, err
}


func (r *RequestRepository) UpdateResubmitRequest(ctx context.Context, requestID uuid.UUID, attachments []models.Attachment, studentID uuid.UUID) error {
    return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
        if len(attachments) > 0 {
            if err := tx.Create(&attachments).Error; err != nil {
                return err
            }
        }

        if err := tx.Model(&models.Request{}).
            Where("request_id = ?", requestID).
            Update("status", models.StatusPendingSD).Error; err != nil {
            return err
        }

        if err := tx.Create(&models.ApproveLog{
            ApproveID:  uuid.New(),
            RequestID:  requestID,
            ApproverID: studentID,
            Status:     models.StatusPendingSD,
            Comment:    "นิสิตแก้ไขและส่งเอกสารเพิ่มเติมเรียบร้อยแล้ว",
            Time:       time.Now(),
        }).Error; err != nil {
            return err
        }

        return nil
    })
}

func (r *RequestRepository) UpdateStatusByPeriod(ctx context.Context, periodID uuid.UUID, fromStatus string, toStatus string) error {
    return r.db.WithContext(ctx).
        Model(&models.Request{}).
        Where("period_id = ? AND status = ?", periodID, fromStatus).
        Update("status", toStatus).Error
}

func (r *RequestRepository) UpdatePresidentStatusByPeriod(ctx context.Context, periodID uuid.UUID, fromStatus string, toStatus string, approverID uuid.UUID, comment string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var requestIDs []uuid.UUID
		if err := tx.Model(&models.Request{}).
			Select("Request.request_id").
			Joins(`JOIN "Award" a ON "Request".award_id = a.award_id AND "Request".campus_id = a.campus_id`).
			Where("a.period_id = ? AND Request.status = ?", periodID, fromStatus).
			Pluck("request_id", &requestIDs).Error; err != nil {
			return err
		}

		if len(requestIDs) == 0 {
			return nil
		}

		if err := tx.Model(&models.Request{}).
			Where("request_id IN ?", requestIDs).
			Update("status", toStatus).Error; err != nil {
			return err
		}

		now := time.Now()
		for _, reqID := range requestIDs {
			log := models.ApproveLog{
				ApproveID:  uuid.New(),
				ApproverID: approverID,
				RequestID:  reqID,
				Status:     models.RequestStatus(toStatus),
				Comment:    comment,
				Time:       now,
			}
			if err := tx.Create(&log).Error; err != nil {
				return err
			}
		}

		return nil
	})
}

func (r *RequestRepository) GetByRefIDPrefix(ctx context.Context, prefix string, status models.RequestStatus) ([]*models.Request, error) {
    var requests []*models.Request
    
    err := r.db.WithContext(ctx).
        Preload("Owner").
        Preload("Award").
        Joins("JOIN \"User\" ON \"User\".user_id = \"Request\".request_owner").
        Where("\"User\".ref_id LIKE ? AND \"Request\".status = ?", prefix+"%", status).
        Find(&requests).Error

    return requests, err
}

func (r *RequestRepository) GetRequestsByCampus(ctx context.Context, campusID int) ([]*models.Request, error) {
    var requests []*models.Request
    
    err := r.db.WithContext(ctx).
        Preload("Owner").
        Preload("Award").
        Where("campus_id = ?", campusID).
        Order("created_at DESC").
        Find(&requests).Error

    return requests, err
}