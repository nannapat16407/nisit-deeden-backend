package psql

import (
	"context"
	"strconv"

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

func (r *StudentRepository) CreateRequestWithAttachments(ctx context.Context, req *models.Request, attachments []models.Attachment) error {
    return r.db.WithContext(ctx).Create(req).Error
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