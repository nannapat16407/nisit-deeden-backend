package repositories

import (
	"context"
	"time"

	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/domain/models"
	"github.com/google/uuid"
)

type PeriodRepository interface {
	UpdateFilePath(ctx context.Context, periodID uuid.UUID, field string, path string) error
	CheckOverlap(ctx context.Context, campusID int, start, end time.Time) (bool, error)
	CheckOverlapExcludeID(ctx context.Context, campusID int, start, end time.Time, excludeID uuid.UUID) (bool, error)
	GetPeriodByID(ctx context.Context, id uuid.UUID) (*models.Period, error)
	FindHistory(ctx context.Context) ([]*models.Period, error)
}