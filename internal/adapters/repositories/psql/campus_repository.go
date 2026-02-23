package psql

import (
    "context"
    "fmt"

    "github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/domain/models"
    "gorm.io/gorm"
)

type CampusRepository struct {
    db *gorm.DB
}

func ProvideCampusRepository(db *gorm.DB) *CampusRepository {
    return &CampusRepository{db: db}
}

func (r *CampusRepository) CreateCampus(ctx context.Context, campus models.Campus) (models.Campus, error) {
    if err := r.db.WithContext(ctx).Create(&campus).Error; err != nil {
        return models.Campus{}, err
    }
    return campus, nil
}

func (r *CampusRepository) FindAllCampuses(ctx context.Context) ([]models.Campus, error) {
    var campuses []models.Campus
    if err := r.db.WithContext(ctx).Find(&campuses).Error; err != nil {
        return nil, err
    }
    return campuses, nil
}

func (r *CampusRepository) FindCampusByID(ctx context.Context, id int) (*models.Campus, error) {
    var campus models.Campus
    if err := r.db.WithContext(ctx).Where("campus_id = ?", id).First(&campus).Error; err != nil {
        return nil, err
    }
    return &campus, nil
}

func (r *CampusRepository) UpdateCampus(ctx context.Context, id int, updates map[string]interface{}) error {
    result := r.db.WithContext(ctx).
        Model(&models.Campus{}).
        Where("campus_id = ?", id).
        Updates(updates)

    if result.Error != nil {
        return result.Error
    }

    if result.RowsAffected == 0 {
        return fmt.Errorf("campus with id %d not found", id)
    }

    return nil
}