package repositories

import (
	"context"

	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/domain/models"
	"github.com/google/uuid"
)

type AnnouncementRepository interface {
    Create(ctx context.Context, announcement *models.Announcement) error
    FindAll(ctx context.Context) ([]*models.Announcement, error)
    FindByID(ctx context.Context, id uuid.UUID) (*models.Announcement, error)
    Update(ctx context.Context, announcement *models.Announcement) error
    Delete(ctx context.Context, id uuid.UUID) error
    FindPublicAnnouncements(ctx context.Context, campusID int) ([]*models.Announcement, error)
    GetAnnouncementByID(ctx context.Context, id uuid.UUID) (*models.Announcement, error)
}