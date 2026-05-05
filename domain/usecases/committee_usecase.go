package usecases

import (
	"context"
	"errors"
	"fmt"

	"github.com/nannapat16407/nisit-deeden-backend/domain/models"
	"github.com/nannapat16407/nisit-deeden-backend/domain/repositories"
	"github.com/nannapat16407/nisit-deeden-backend/domain/requests"
	"github.com/nannapat16407/nisit-deeden-backend/domain/responses"
	"github.com/nannapat16407/nisit-deeden-backend/utils"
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

func (u *CommitteeUseCase) BulkReviewApplications(ctx context.Context, userID uuid.UUID, req requests.BulkReviewRequest) error {
    campusID, err := u.userRepo.GetCampusIDByUserID(ctx, userID)
    if err != nil {
        return fmt.Errorf("ไม่สามารถระบุวิทยาเขตของกรรมการได้: %w", err)
    }

    approveUUIDs := u.toUUIDs(req.ApproveIDs)
    rejectUUIDs := u.toUUIDs(req.RejectIDs)

    return u.requestRepo.BulkUpdateStatus(
        ctx, 
        approveUUIDs, 
        rejectUUIDs, 
        models.StatusPendingPresident, 
        models.StatusRejectedCommittee,
        userID,
        req.Comment,
        campusID,
    )
}

func (u *CommitteeUseCase) toUUIDs(ids []string) []uuid.UUID {
    res := make([]uuid.UUID, 0)
    for _, id := range ids {
        if val, err := uuid.Parse(id); err == nil {
            res = append(res, val)
        }
    }
    return res
}