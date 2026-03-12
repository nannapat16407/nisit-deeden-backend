package psql

import (
	"context"

	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/domain/models"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type AnnouncementRepository struct {
    db *gorm.DB
}

func ProvideAnnouncementRepository(db *gorm.DB) *AnnouncementRepository {
    return &AnnouncementRepository{db: db}
}

func (r *AnnouncementRepository) Create(ctx context.Context, a *models.Announcement) error {
    return r.db.WithContext(ctx).Create(a).Error
}

func (r *AnnouncementRepository) FindAll(ctx context.Context) ([]*models.Announcement, error) {
    var announcements []*models.Announcement
    err := r.db.WithContext(ctx).Order("created_at DESC").Find(&announcements).Error
    return announcements, err
}

func (r *AnnouncementRepository) FindByID(ctx context.Context, id uuid.UUID) (*models.Announcement, error) {
    var a models.Announcement
    err := r.db.WithContext(ctx).First(&a, "announcement_id = ?", id).Error
    return &a, err
}

func (r *AnnouncementRepository) Update(ctx context.Context, a *models.Announcement) error {
    return r.db.WithContext(ctx).Save(a).Error
}

func (r *AnnouncementRepository) Delete(ctx context.Context, id uuid.UUID) error {
    return r.db.WithContext(ctx).Delete(&models.Announcement{}, "announcement_id = ?", id).Error
}

func (r *AnnouncementRepository) FindPublicAnnouncements(ctx context.Context, campusID int) ([]*models.Announcement, error) {
    var announcements []*models.Announcement
    
    err := r.db.WithContext(ctx).
        Preload("Campus"). 
        Where("is_active = ? AND (campus_id = ? OR campus_id = 0)", true, campusID).
        Order("created_at DESC").
        Find(&announcements).Error
        
    return announcements, err
}

func (r *AnnouncementRepository) GetAnnouncementByID(ctx context.Context, id uuid.UUID) (*models.Announcement, error) {
    var announcement models.Announcement
    
    err := r.db.WithContext(ctx).
        Preload("Campus").
        Where("announcement_id = ?", id).
        First(&announcement).Error
        
    if err != nil {
        return nil, err
    }
    
    return &announcement, nil
}