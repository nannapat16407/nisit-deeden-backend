package repositories

import (
	"context"

	"github.com/nannapat16407/nisit-deeden-backend/domain/models"
	"github.com/google/uuid"
)

type SDRepository interface {
	SavePeriod(ctx context.Context, period *models.Period) error
	FindAllPeriods(ctx context.Context, campusID int) ([]*models.Period, error)
	SaveAward(ctx context.Context, award *models.Award) error

	UpdatePeriod(ctx context.Context, id uuid.UUID, period *models.Period) error
    DeletePeriod(ctx context.Context, id uuid.UUID) error
    UpdateAward(ctx context.Context, id uuid.UUID, award *models.Award) error
    DeleteAward(ctx context.Context, id uuid.UUID) error
	GetAwardByID(ctx context.Context, id uuid.UUID) (*models.Award, error)
	FindAwardsByCampus(ctx context.Context, campusID int) ([]*models.Award, error)
	GetCurrentPeriodWithAwards(ctx context.Context, campusID int) (*models.Period, error)
	FindPeriodsWithAwardsByCampus(ctx context.Context, campusID int) ([]*models.Period, error)
	GetAwardById(ctx context.Context, id uuid.UUID) (*models.Award, error)
	FindPeriodByID(ctx context.Context, id uuid.UUID) (*models.Period, error)
}