package psql

import (
	"context"

	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/domain/models"
	"gorm.io/gorm"
)

type DepartmentRepository struct {
	db *gorm.DB
}

func ProvideDepartmentRepository(db *gorm.DB) *DepartmentRepository {
	return &DepartmentRepository{
		db: db,
	}
}

func (r *DepartmentRepository) FindByNameAndFaculty(ctx context.Context, campusID int, facultyName, deptName string) (*models.Department, error) {
    var dept models.Department
    err := r.db.WithContext(ctx).
        Joins("JOIN \"Faculty\" ON \"Faculty\".faculty_id = \"Department\".faculty_id").
        Where("\"Faculty\".campus_id = ? AND \"Faculty\".faculty_name = ? AND \"Department\".department_name = ?", 
            campusID, facultyName, deptName).
        First(&dept).Error
    return &dept, err
}

func (r *DepartmentRepository) CreateDepartment(ctx context.Context, dept models.Department) (models.Department, error) {
    if err := r.db.WithContext(ctx).Create(&dept).Error; err != nil {
        return models.Department{}, err
    }
    return dept, nil
}

func (r *DepartmentRepository) FindDepartmentsByFaculty(ctx context.Context, facultyID int) ([]models.Department, error) {
    var depts []models.Department
    err := r.db.WithContext(ctx).
        Preload("Faculty.Campus"). 
        Where("faculty_id = ?", facultyID).
        Find(&depts).Error
    return depts, err
}

func (r *DepartmentRepository) FindDepartmentByID(ctx context.Context, facultyID, deptID int) (*models.Department, error) {
    var dept models.Department
    err := r.db.WithContext(ctx).
        Preload("Faculty.Campus").
        Where("faculty_id = ? AND department_id = ?", facultyID, deptID).
        First(&dept).Error
    return &dept, err
}

func (r *DepartmentRepository) UpdateDepartment(ctx context.Context, dept models.Department) (models.Department, error) {
	if err := r.db.WithContext(ctx).Save(&dept).Error; err != nil {
		return models.Department{}, err
	}
	return dept, nil
}