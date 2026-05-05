package psql

import (
	"context"
	"errors"
	"time"

	"github.com/nannapat16407/nisit-deeden-backend/domain/models"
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

func (r *SDRepository) FindAllPeriods(ctx context.Context, campusID int) ([]*models.Period, error) {
    var periods []*models.Period
    
    err := r.db.WithContext(ctx).
        Preload("Awards"). 
        Preload("Campus").
        Where("campus_id = ? OR campus_id = 0", campusID).
        Order("academic_year DESC, semester DESC").
        Find(&periods).Error
        
    return periods, err
}

func (r *SDRepository) UpdatePeriod(ctx context.Context, id uuid.UUID, period *models.Period) error {
    return r.db.WithContext(ctx).Model(&models.Period{}).Where("period_id = ?", id).Updates(period).Error
}

func (r *SDRepository) DeletePeriod(ctx context.Context, id uuid.UUID) error {
    return r.db.WithContext(ctx).Delete(&models.Period{}, "period_id = ?", id).Error
}

func (r *SDRepository) SaveAward(ctx context.Context, award *models.Award) error {
    if err := r.db.WithContext(ctx).Create(award).Error; err != nil {
        return err
    }
    
    return r.db.WithContext(ctx).
        Preload("Period").
        Preload("Campus").
        First(award, "award_id = ?", award.AwardID).Error
}

func (r *SDRepository) UpdateAward(ctx context.Context, id uuid.UUID, award *models.Award) error {
    if err := r.db.WithContext(ctx).
        Model(&models.Award{}).
        Where("award_id = ?", id).
        Select("award_type", "award_name", "is_active", "description", "requirement_json", "template_file_url").
        Updates(award).Error; err != nil {
        return err
    }
    
    return r.db.WithContext(ctx).
        Preload("Period").
        Preload("Campus").
        First(award, "award_id = ?", id).Error
}
func (r *SDRepository) DeleteAward(ctx context.Context, id uuid.UUID) error {
    return r.db.WithContext(ctx).Delete(&models.Award{}, "award_id = ?", id).Error
}

func (r *SDRepository) GetAwardByID(ctx context.Context, id uuid.UUID) (*models.Award, error) {
    var award models.Award
    err := r.db.WithContext(ctx).Preload("Period").Preload("Campus").Where("award_id = ?", id).First(&award).Error
    return &award, err
}

func (r *SDRepository) FindAwardsByCampus(ctx context.Context, campusID int) ([]*models.Award, error) {
    var awards []*models.Award
    
    err := r.db.WithContext(ctx).
        Where("campus_id = ? AND is_active = ?", campusID, true).
        Order("award_name ASC").
        Find(&awards).Error
        
    return awards, err
}

func (r *SDRepository) GetCurrentPeriodWithAwards(ctx context.Context, campusID int) (*models.Period, error) {
    var period models.Period

    err := r.db.WithContext(ctx).
        Preload("Awards", "is_active = ?", true).
        Preload("Awards.Campus").
        Where("? BETWEEN period_start AND period_end AND (campus_id = ? OR campus_id = 0)",
            time.Now(), campusID).
        First(&period).Error

    if errors.Is(err, gorm.ErrRecordNotFound) {
        return nil, nil
    }
    if err != nil {
        return nil, err
    }

    return &period, nil
}

func (r *SDRepository) FindPeriodsWithAwardsByCampus(ctx context.Context, campusID int) ([]*models.Period, error) {
    var periods []*models.Period
    
    err := r.db.WithContext(ctx).
        Preload("Awards"). 
        Where("campus_id = ? OR campus_id = 0", campusID).
        Order("academic_year DESC, semester DESC").
        Find(&periods).Error
        
    return periods, err
}

func (r *SDRepository) GetAwardById(ctx context.Context, id uuid.UUID) (*models.Award, error) {
    var award models.Award
    err := r.db.WithContext(ctx).Preload("Period").Preload("Campus").Where("award_id = ?", id).First(&award).Error
    return &award, err
}

func (r *SDRepository) FindPeriodByID(ctx context.Context, id uuid.UUID) (*models.Period, error) {
    var period models.Period
    
    err := r.db.WithContext(ctx).
        Preload("Awards").
        Preload("Campus").
        Where("period_id = ?", id).
        First(&period).Error
        
    if err != nil {
        return nil, err
    }
    
    return &period, nil
}