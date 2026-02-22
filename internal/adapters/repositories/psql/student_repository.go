package psql

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/domain/models"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type StudentRepository struct {
	db *gorm.DB
}

func ProvideStudentRepository(db *gorm.DB) *StudentRepository {
	return &StudentRepository{db: db}
}

func (r *StudentRepository) FindAllActiveAwards(ctx context.Context) ([]*models.Award, error) {
	var awards []*models.Award
	err := r.db.WithContext(ctx).
		Preload("Campus").
		Preload("Period").
		Where("is_active = ?", true).Find(&awards).Error
	return awards, err
}

func (r *StudentRepository) CreateRequestWithAttachments(
    ctx context.Context, 
    req *models.Request, 
    attachments []models.Attachment, 
    refID int,
) error {
    return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
        if err := tx.Create(req).Error; err != nil {
            return err
        }

        if err := r.createInitialLog(tx, req.RequestID, req.Status, refID, "นิสิตยื่นคำร้อง (รอหัวหน้าภาควิชาตรวจสอบ)"); err != nil {
            return err
        }

        return nil
    })
}

func (r *StudentRepository) createInitialLog(
    tx *gorm.DB, 
    requestID uuid.UUID, 
    status models.RequestStatus, 
    refID int,
    comment string,
) error {
    var headUserIDStr string 

    err := tx.Model(&models.User{}).
        Select("\"User\".user_id").
        Joins("JOIN \"Role\" ON \"Role\".role_id = \"User\".role_id").
        Where("\"Role\".role_name = ? AND \"User\".ref_id = ?", "DEPARTMENT_HEAD", strconv.Itoa(refID)).
        Limit(1).
        Scan(&headUserIDStr).Error

    if err != nil || headUserIDStr == "" {
        return fmt.Errorf("ไม่พบหัวหน้าภาควิชาสำหรับรหัส %d: %w", refID, err)
    }

    headUserID, err := uuid.Parse(headUserIDStr)
    if err != nil {
        return fmt.Errorf("รูปแบบ UUID ของหัวหน้าภาควิชาไม่ถูกต้อง: %w", err)
    }

    return tx.Create(&models.ApproveLog{
        ApproveID:  uuid.New(),
        RequestID:  requestID,
        ApproverID: headUserID,
        Status:     status,
        Comment:    comment,
        Time:       time.Now(),
    }).Error
}

func (r *StudentRepository) FindRequestsByOwner(ctx context.Context, userID uuid.UUID) ([]*models.Request, error) {
	var requests []*models.Request
	err := r.db.WithContext(ctx).
		Preload("Attachments").
		Preload("Award").
		Preload("Award.Period").
		Preload("Campus").
		Where("request_owner = ?", userID).
		Order("created_at DESC").Find(&requests).Error
	return requests, err
}

func (r *StudentRepository) FindAwardsByCampus(ctx context.Context, campusID int) ([]*models.Award, error) {
	var awards []*models.Award
    err := r.db.WithContext(ctx).
        Preload("Period"). 
        Where("campus_id = ? AND is_active = ?", campusID, true).
        Find(&awards).Error
        
    return awards, err
}

func (r *StudentRepository) GetStudentCampusID(ctx context.Context, deptID int) (int, error) {
	var dept models.Department
	err := r.db.WithContext(ctx).
		Preload("Faculty").
		Where("department_id = ?", deptID).
		First(&dept).Error
	if err != nil {
		return 0, err
	}
	return dept.Faculty.CampusID, nil
}

func (r *StudentRepository) GetDepartmentByRefID(ctx context.Context, refID string) (*models.Department, error) {
    var dept models.Department
    
    deptID, _ := strconv.Atoi(refID)

    err := r.db.WithContext(ctx).
        Preload("Faculty").
        Where("department_id = ?", deptID).
        First(&dept).Error

    return &dept, err
}

func (r *StudentRepository) ExistsByOwnerAndAward(ctx context.Context, ownerID uuid.UUID, awardID uuid.UUID) (bool, error) {
    var count int64
    err := r.db.WithContext(ctx).Model(&models.Request{}).
        Where("request_owner = ? AND award_id = ?", ownerID, awardID).
        Count(&count).Error
        
    return count > 0, err
}