package repositories

import (
	"context"

	"github.com/nannapat16407/nisit-deeden-backend/domain/models"
)

type DepartmentHeadRepository interface {
	FindRequestsByDepartment(ctx context.Context, deptID string, status models.RequestStatus) ([]*models.Request, error)
}