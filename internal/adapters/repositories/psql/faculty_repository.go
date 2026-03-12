package psql

import (
	"context"

	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/domain/models"
	"gorm.io/gorm"
)

type FacultyRepository struct {
	db *gorm.DB
}

func ProvideFacultyRepository(db *gorm.DB) *FacultyRepository {
	return &FacultyRepository{
		db: db,
	}
}

func (r *FacultyRepository) CreateFaculty(ctx context.Context, faculty models.Faculty) (models.Faculty, error) {
    if err := r.db.WithContext(ctx).Create(&faculty).Error; err != nil {
        return models.Faculty{}, err
    }
    return faculty, nil
}

func (r *FacultyRepository) FindFacultiesByCampusID(ctx context.Context, campusID int) ([]models.Faculty, error) {
    var faculties []models.Faculty
    err := r.db.WithContext(ctx).
        Where("campus_id = ?", campusID).
        Find(&faculties).Error
    return faculties, err
}

func (r *FacultyRepository) FindFacultyByID(ctx context.Context, campusID int, facultyID int) (*models.Faculty, error) {
    var faculty models.Faculty
    err := r.db.WithContext(ctx).
        Where("campus_id = ? AND faculty_id = ?", campusID, facultyID).
        First(&faculty).Error
    return &faculty, err
}

func (r *FacultyRepository) UpdateFaculty(ctx context.Context, campusID, facultyID int, updates map[string]interface{}) error {
    return r.db.WithContext(ctx).Model(&models.Faculty{}).
        Where("campus_id = ? AND faculty_id = ?", campusID, facultyID).
        Updates(updates).Error
}