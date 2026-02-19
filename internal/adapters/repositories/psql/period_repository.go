package psql

import (
	"context"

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