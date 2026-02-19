package psql

import (
	"context"
	"time"

	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/domain/models"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type PeriodRepository struct {
	db *gorm.DB
}

func ProvidePeriodRepository(db *gorm.DB) *PeriodRepository {
	return &PeriodRepository{db: db}
}

func (r *PeriodRepository) UpdateFilePath(ctx context.Context, periodID uuid.UUID, field string, path string) error {
    return r.db.WithContext(ctx).Model(&models.Period{}).
        Where("period_id = ?", periodID).
        Update(field, path).Error
}

func (r *PeriodRepository) CheckOverlap(ctx context.Context, campusID int, start, end time.Time) (bool, error) {
    var count int64
    err := r.db.WithContext(ctx).Model(&models.Period{}).
        Where("campus_id = ? AND period_start <= ? AND period_end >= ?", campusID, end, start).
        Count(&count).Error

    return count > 0, err
}

func (r *PeriodRepository) CheckOverlapExcludeID(ctx context.Context, campusID int, start, end time.Time, excludeID uuid.UUID) (bool, error) {
    var count int64
    err := r.db.WithContext(ctx).Model(&models.Period{}).
        Where("campus_id = ? AND period_id != ? AND period_start <= ? AND period_end >= ?", 
            campusID, excludeID, end, start).
        Count(&count).Error

    return count > 0, err
}

func (r *PeriodRepository) GetPeriodByID(ctx context.Context, id uuid.UUID) (*models.Period, error) {
    var period models.Period
    err := r.db.WithContext(ctx).Where("period_id = ?", id).First(&period).Error
    if err != nil {
        return nil, err
    }
    return &period, nil
}