package psql

import (
	"context"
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

func (r *StudentRepository) CreateRequest(ctx context.Context, req *models.Request) error {
	return r.db.WithContext(ctx).Create(req).Error
}

func (r *StudentRepository) FindRequestsByOwner(ctx context.Context, userID uuid.UUID) ([]*models.Request, error) {
	var requests []*models.Request
	err := r.db.WithContext(ctx).
		Preload("Award").
		Preload("Campus").
		Where("request_owner = ?", userID).
		Order("created_at DESC").Find(&requests).Error
	return requests, err
}