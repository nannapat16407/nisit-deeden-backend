package usecases

import (
	"context"
	"errors"

	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/domain/models"
	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/domain/repositories"
	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/domain/responses"
	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/utils"
	"github.com/google/uuid"
)

type PresidentUseCase struct {
	requestRepo repositories.RequestRepository
	userRepo   repositories.UserRepository
}

func ProvidePresidentUseCase(requestRepo repositories.RequestRepository, userRepo repositories.UserRepository) *PresidentUseCase {
	return &PresidentUseCase{
		requestRepo: requestRepo,
		userRepo:   userRepo,
	}
}

func (u *PresidentUseCase) GetPendingApplications(ctx context.Context, userID uuid.UUID) ([]responses.ApplicationResponse, error) {
    campusID, err := u.userRepo.GetCampusIDByUserID(ctx, userID)
    if err != nil {
        return nil, errors.New("ไม่สามารถระบุวิทยาเขตของประธานได้")
    }

    requests, err := u.requestRepo.FindByStatusAndCampus(ctx, models.StatusPendingPresident, campusID)
    if err != nil {
        return nil, err
    }

    return utils.MapToApplicationResponses(requests), nil
}