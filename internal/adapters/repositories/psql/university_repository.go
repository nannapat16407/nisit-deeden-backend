package psql

import (
	"context"

	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/domain/models"
	"gorm.io/gorm"
)

type UniversityRepository struct {
	db *gorm.DB
}

func ProvideUniversityRepository(db *gorm.DB) *UniversityRepository {
	return &UniversityRepository{db: db}
}

func (r *UniversityRepository) GetCampuses(ctx context.Context) ([]models.Campus, error) {
    var campuses []models.Campus
    err := r.db.WithContext(ctx).Find(&campuses).Error
    return campuses, err
}

func (r *UniversityRepository) GetFacultiesByCampus(ctx context.Context, campusID int) ([]models.Faculty, error) {
    var faculties []models.Faculty
    err := r.db.WithContext(ctx).Where("campus_id = ?", campusID).Find(&faculties).Error
    return faculties, err
}

func (r *UniversityRepository) GetDepartmentsByFaculty(ctx context.Context, facultyID int) ([]models.Department, error) {
    var depts []models.Department
    err := r.db.WithContext(ctx).Where("faculty_id = ?", facultyID).Find(&depts).Error
    return depts, err
}