package psql

import (
	"context"

	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/domain/models"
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
        Preload("Award.Period").
        Where("status = ? AND EXISTS (SELECT 1 FROM \"User\" WHERE \"User\".user_id = \"Request\".request_owner AND \"User\".ref_id = ?)", status, deptID).
        Find(&requests).Error
        
    return requests, err
}