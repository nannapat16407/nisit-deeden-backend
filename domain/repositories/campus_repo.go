package repositories

import (
	"context"

	"github.com/nannapat16407/nisit-deeden-backend/domain/models"
)

type CampusRepository interface {
	CreateCampus(ctx context.Context, req models.Campus) (models.Campus, error)
	FindAllCampuses(ctx context.Context) ([]models.Campus, error)
	FindCampusByID(ctx context.Context, id int) (*models.Campus, error)
	UpdateCampus(ctx context.Context, id int, updates map[string]interface{}) error
}