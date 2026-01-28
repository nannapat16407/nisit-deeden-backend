package usecases

import (
	"context"

	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/domain/models"
	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/domain/repositories"
	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/domain/requests"
	"github.com/google/uuid"
)

type SDUseCase struct {
	repo repositories.SDRepository
}

func ProvideSDUseCase(repo repositories.SDRepository) *SDUseCase {
	return &SDUseCase{repo: repo}
}

func (u *SDUseCase) AdminCreatePeriod(ctx context.Context, req requests.CreatePeriodRequest) (*models.Period, error) {
	period := &models.Period{
		PeriodID:     uuid.New(),
		AcademicYear: req.AcademicYear,
		Semester:     req.Semester,
		PeriodStart:  req.PeriodStart,
		PeriodEnd:    req.PeriodEnd,
		CampusID:     req.CampusID,
	}

	if err := u.repo.SavePeriod(ctx, period); err != nil {
		return nil, err
	}

	return period, nil
}

func (u *SDUseCase) AdminGetAllPeriods(ctx context.Context) ([]*models.Period, error) {
	return u.repo.FindAllPeriods(ctx)
}

func (u *SDUseCase) AdminCreateAward(ctx context.Context, req requests.CreateAwardRequest) (*models.Award, error) {
	award := &models.Award{
		AwardID:         uuid.New(),
		CampusID:        req.CampusID,
		AwardType:       req.AwardType,
		AwardName:       req.AwardName,
		Description:     req.Description,
		TemplateFileURL: req.TemplateFileURL,
		RequirementJSON: req.RequirementJSON,
		PeriodID:        req.PeriodID,
		IsActive:        true,
	}

	if err := u.repo.SaveAward(ctx, award); err != nil {
		return nil, err
	}

	return award, nil
}