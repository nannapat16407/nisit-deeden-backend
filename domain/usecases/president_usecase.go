package usecases

import (
	"context"
	"errors"

	"github.com/nannapat16407/nisit-deeden-backend/domain/models"
	"github.com/nannapat16407/nisit-deeden-backend/domain/repositories"
	"github.com/nannapat16407/nisit-deeden-backend/domain/responses"
	"github.com/nannapat16407/nisit-deeden-backend/utils"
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