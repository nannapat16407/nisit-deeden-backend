package usecases

import (
	"context"
	"errors"

	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/domain/models"
	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/domain/repositories"
	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/domain/responses"
	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/utils"
	"github.com/google/uuid"
)

type CommitteeUseCase struct {
	userRepo 	repositories.UserRepository
	requestRepo repositories.RequestRepository
}

func ProvideCommitteeUseCase( userRepo repositories.UserRepository, requestRepo repositories.RequestRepository) *CommitteeUseCase {
	return &CommitteeUseCase{
		userRepo: userRepo,
		requestRepo: requestRepo,
	}
}

func (u *CommitteeUseCase) GetPendingApplications(ctx context.Context, userID uuid.UUID) ([]responses.ApplicationResponse, error) {
    campusID, err := u.userRepo.GetCampusIDByUserID(ctx, userID)
    if err != nil {
        return nil, errors.New("ไม่สามารถระบุวิทยาเขตของกรรมการได้")
    }

    requests, err := u.requestRepo.FindByStatusAndCampus(ctx, models.StatusPendingCommittee, campusID)
    if err != nil {
        return nil, err
    }

    return utils.MapToApplicationResponses(requests), nil
}