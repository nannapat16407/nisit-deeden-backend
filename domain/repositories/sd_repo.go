package repositories

import (
	"context"
	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/domain/models"
)

type SDRepository interface {
	SavePeriod(ctx context.Context, period *models.Period) error
	FindAllPeriods(ctx context.Context) ([]*models.Period, error)
	SaveAward(ctx context.Context, award *models.Award) error
}