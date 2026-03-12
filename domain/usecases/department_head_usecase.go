package usecases

import (
	"context"

	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/domain/models"
	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/domain/repositories"
	"github.com/google/uuid"
)

type DepartmentHeadUseCase struct {
	repo     repositories.DepartmentHeadRepository
	userRepo repositories.UserRepository
}

func ProvideDepartmentHeadUseCase(repo repositories.DepartmentHeadRepository, userRepo repositories.UserRepository) *DepartmentHeadUseCase {
	return &DepartmentHeadUseCase{repo: repo, userRepo: userRepo}
}

func (u *DepartmentHeadUseCase) GetRequestsForHead(ctx context.Context, headID uuid.UUID) ([]*models.Request, error) {
	head, err := u.userRepo.GetUserByID(ctx, headID)
	if err != nil {
		return nil, err
	}

	return u.repo.FindRequestsByDepartment(ctx, head.RefID, models.StatusPendingHead)
}