package usecases

import (
	"context"
	"errors"

	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/domain/models"
	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/domain/repositories"
	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/domain/requests"
	"github.com/google/uuid"
)

type RequestUseCase struct {
    repo     repositories.RequestRepository
    userRepo repositories.UserRepository
}

func ProvideRequestUseCase(repo repositories.RequestRepository, userRepo repositories.UserRepository) *RequestUseCase {
	return &RequestUseCase{repo: repo, userRepo: userRepo}
}

func (u *RequestUseCase) ReviewRequest(ctx context.Context, userID uuid.UUID, requestID uuid.UUID, dto requests.ReviewRequest) error {
    approver, _ := u.userRepo.AdminGetUserByID(ctx, userID)
    request, _ := u.repo.GetByID(ctx, requestID)

    var nextStatus models.RequestStatus

    switch approver.Role.RoleName {
    case "DEPARTMENT_HEAD":
        if request.Status != models.StatusPendingHead { return errors.New("ไม่อยู่ในขั้นตอนของหัวหน้าภาค") }
        if dto.Action == "approve" { nextStatus = models.StatusPendingViceDean } else { nextStatus = models.StatusRejectedHead }

    case "VICE_DEAN":
        if request.Status != models.StatusPendingViceDean { return errors.New("ไม่อยู่ในขั้นตอนของรองคณบดี") }
        if dto.Action == "approve" { nextStatus = models.StatusPendingDean } else { nextStatus = models.StatusRejectedViceDean }

    case "DEAN":
        if request.Status != models.StatusPendingDean { return errors.New("ไม่อยู่ในขั้นตอนของคณบดี") }
        if dto.Action == "approve" { nextStatus = models.StatusPendingSD } else { nextStatus = models.StatusRejectedDean }

    default:
        return errors.New("ท่านไม่มีสิทธิ์ในการพิจารณาคำร้องนี้")
    }

    return u.repo.UpdateStatusWithLog(ctx, requestID, nextStatus, userID)
}