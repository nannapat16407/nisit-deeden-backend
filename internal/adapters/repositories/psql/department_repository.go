package psql

import (
	"context"

	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/domain/models"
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