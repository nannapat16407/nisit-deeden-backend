package psql

import (
	"context"
	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/domain/models"
	"gorm.io/gorm"
)

type DepartmentHeadRepository struct {
	db *gorm.DB
}

func ProvideDepartmentHeadRepository(db *gorm.DB) *DepartmentHeadRepository {
	return &DepartmentHeadRepository{db: db}
}

func (r *DepartmentHeadRepository) FindRequestsByDepartment(ctx context.Context, deptID string, status models.RequestStatus) ([]*models.Request, error) {
	var requests []*models.Request
	
	err := r.db.WithContext(ctx).
		Preload("Owner").
		Preload("Award").
		Joins("JOIN \"User\" ON \"User\".user_id = \"Request\".request_owner").
		Where("\"User\".ref_id = ? AND \"Request\".status = ?", deptID, status).
		Find(&requests).Error

	return requests, err
}