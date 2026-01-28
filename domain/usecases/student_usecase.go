package usecases

import (
	"context"
	"time"

	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/domain/models"
	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/domain/repositories"
	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/domain/requests"
	"github.com/google/uuid"
)

type StudentUseCase struct {
	repo repositories.StudentRepository
}

func ProvideStudentUseCase(repo repositories.StudentRepository) *StudentUseCase {
	return &StudentUseCase{repo: repo}
}

func (u *StudentUseCase) GetAvailableAwards(ctx context.Context) ([]*models.Award, error) {
	return u.repo.FindAllActiveAwards(ctx)
}

func (u *StudentUseCase) SubmitApplication(ctx context.Context, userID uuid.UUID, req requests.CreateApplicationRequest) (*models.Request, error) {
	application := &models.Request{
		RequestID:    uuid.New(),
		CampusID:     req.CampusID,
		RequestOwner: userID,
		CreatedAt:    time.Now(),
		AwardID:      req.AwardID,
		Status:       models.StatusPendingHead,
	}

	if err := u.repo.CreateRequest(ctx, application); err != nil {
		return nil, err
	}
	return application, nil
}

func (u *StudentUseCase) GetMyApplications(ctx context.Context, userID uuid.UUID) ([]*models.Request, error) {
	return u.repo.FindRequestsByOwner(ctx, userID)
}