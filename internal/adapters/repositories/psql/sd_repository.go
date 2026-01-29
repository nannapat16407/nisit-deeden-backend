package psql

import (
	"context"

	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/domain/models"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type SDRepository struct {
	db *gorm.DB
}

func ProvideSDRepository(db *gorm.DB) *SDRepository {
	return &SDRepository{db: db}
}

func (r *SDRepository) SavePeriod(ctx context.Context, period *models.Period) error {
	return r.db.WithContext(ctx).Create(period).Error
}

func (r *SDRepository) FindAllPeriods(ctx context.Context) ([]*models.Period, error) {
	var periods []*models.Period
	err := r.db.WithContext(ctx).Preload("Campus").Find(&periods).Error
	return periods, err
}

func (r *SDRepository) SaveAward(ctx context.Context, award *models.Award) error {
	return r.db.WithContext(ctx).Create(award).Error
}

func (r *SDRepository) UpdatePeriod(ctx context.Context, id uuid.UUID, period *models.Period) error {
    return r.db.WithContext(ctx).Model(&models.Period{}).Where("period_id = ?", id).Updates(period).Error
}

func (r *SDRepository) DeletePeriod(ctx context.Context, id uuid.UUID) error {
    return r.db.WithContext(ctx).Delete(&models.Period{}, "period_id = ?", id).Error
}

func (r *SDRepository) UpdateAward(ctx context.Context, id uuid.UUID, award *models.Award) error {
    return r.db.WithContext(ctx).Model(&models.Award{}).Where("award_id = ?", id).Updates(award).Error
}

func (r *SDRepository) DeleteAward(ctx context.Context, id uuid.UUID) error {
    return r.db.WithContext(ctx).Delete(&models.Award{}, "award_id = ?", id).Error
}