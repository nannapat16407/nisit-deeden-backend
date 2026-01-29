package usecases

import (
	"context"
	"strconv"
	"time"

	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/domain/models"
	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/domain/repositories"
	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/domain/requests"
	"github.com/google/uuid"
)

type StudentUseCase struct {
	repo repositories.StudentRepository
	userRepo repositories.UserRepository
}

func ProvideStudentUseCase(repo repositories.StudentRepository, userRepo repositories.UserRepository) *StudentUseCase {
	return &StudentUseCase{repo: repo, userRepo: userRepo}
}

func (u *StudentUseCase) GetAvailableAwards(ctx context.Context, userID uuid.UUID) ([]*models.Award, error) {
	user, err := u.userRepo.AdminGetUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	deptID, _ := strconv.Atoi(user.RefID)

	campusID, err := u.repo.GetStudentCampusID(ctx, deptID)
	if err != nil {
		return nil, err
	}

	return u.repo.FindAwardsByCampus(ctx, campusID)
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