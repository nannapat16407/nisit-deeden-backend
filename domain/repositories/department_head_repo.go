package repositories

import (
	"context"

	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/domain/models"
)

type DepartmentHeadRepository interface {
	FindRequestsByDepartment(ctx context.Context, deptID string, status models.RequestStatus) ([]*models.Request, error)
}