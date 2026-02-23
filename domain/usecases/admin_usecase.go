package usecases

import (
	"context"

	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/domain/models"
	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/domain/repositories"
	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/domain/requests"
	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/domain/responses"
)

type AdminUseCase struct {
	campusRepo repositories.CampusRepository
}

func ProvideAdminUseCase(campusRepo repositories.CampusRepository) *AdminUseCase {
	return &AdminUseCase{campusRepo: campusRepo}
}

func (u *AdminUseCase) CreateCampus(ctx context.Context, req requests.CreateCampusRequest) (responses.CampusResponse, error) {
	campusModel := models.Campus{
		CampusName: req.CampusName,
		IsActive:   true,
	}

	createdCampus, err := u.campusRepo.CreateCampus(ctx, campusModel)
	if err != nil {
		return responses.CampusResponse{}, err
	}

	return responses.CampusResponse{
		CampusID:   createdCampus.CampusID,
		CampusName: createdCampus.CampusName,
		IsActive:   createdCampus.IsActive,
	}, nil
}

func (u *AdminUseCase) GetAllCampuses(ctx context.Context) ([]responses.CampusResponse, error) {
	campuses, err := u.campusRepo.FindAllCampuses(ctx)
	if err != nil {
		return nil, err
	}

	var res []responses.CampusResponse
	for _, c := range campuses {
		res = append(res, responses.CampusResponse{
			CampusID:   c.CampusID,
			CampusName: c.CampusName,
			IsActive:   c.IsActive,
		})
	}
	return res, nil
}

func (u *AdminUseCase) GetCampusByID(ctx context.Context, id int) (*responses.CampusResponse, error) {
	campus, err := u.campusRepo.FindCampusByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return &responses.CampusResponse{
		CampusID:   campus.CampusID,
		CampusName: campus.CampusName,
		IsActive:   campus.IsActive,
	}, nil
}

func (u *AdminUseCase) UpdateCampus(ctx context.Context, id int, req requests.UpdateCampusRequest) error {
    updates := make(map[string]interface{})

    if req.CampusName != "" {
        updates["campus_name"] = req.CampusName
    }

    if req.IsActive != nil {
        updates["is_active"] = *req.IsActive 
    }

    return u.campusRepo.UpdateCampus(ctx, id, updates)
}