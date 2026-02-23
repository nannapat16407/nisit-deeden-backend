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
	facultyRepo repositories.FacultyRepository
}

func ProvideAdminUseCase(campusRepo repositories.CampusRepository, facultyRepo repositories.FacultyRepository) *AdminUseCase {
	return &AdminUseCase{
		campusRepo:  campusRepo,
		facultyRepo: facultyRepo,
	}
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

func (u *AdminUseCase) CreateFaculty(ctx context.Context, req requests.CreateFacultyRequest) (responses.FacultyResponse, error) {
    faculty := models.Faculty{
        CampusID:    req.CampusID,
        FacultyName: req.FacultyName,
        IsActive:    true,
    }

	createdFaculty, err := u.facultyRepo.CreateFaculty(ctx, faculty)
	if err != nil {
		return responses.FacultyResponse{}, err
	}

	return responses.FacultyResponse{
		FacultyID:   createdFaculty.FacultyID,
		CampusID:    createdFaculty.CampusID,
		FacultyName: createdFaculty.FacultyName,
		IsActive:    createdFaculty.IsActive,
	}, nil
}

func (u *AdminUseCase) GetAllFacultiesByCampusID(ctx context.Context, campusID int) ([]responses.FacultyResponse, error) {
    faculties, err := u.facultyRepo.FindFacultiesByCampusID(ctx, campusID)
    if err != nil {
        return nil, err
    }

    var res []responses.FacultyResponse
    for _, f := range faculties {
        res = append(res, responses.FacultyResponse{
            CampusID:    f.CampusID,
            FacultyID:   f.FacultyID,
            FacultyName: f.FacultyName,
            IsActive:    f.IsActive,
        })
    }
    return res, nil
}

func (u *AdminUseCase) GetFacultyByID(ctx context.Context, campusID int, facultyID int) (*responses.FacultyResponse, error) {
    faculty, err := u.facultyRepo.FindFacultyByID(ctx, campusID, facultyID)
    if err != nil {
        return nil, err
    }

    return &responses.FacultyResponse{
        CampusID:    faculty.CampusID,
        FacultyID:   faculty.FacultyID,
        FacultyName: faculty.FacultyName,
        IsActive:    faculty.IsActive,
    }, nil
}

func (u *AdminUseCase) UpdateFaculty(ctx context.Context, campusID, facultyID int, req requests.UpdateFacultyRequest) error {
    updates := make(map[string]interface{})
    if req.FacultyName != nil && *req.FacultyName != "" {
        updates["faculty_name"] = *req.FacultyName
    }
    if req.IsActive != nil {
        updates["is_active"] = *req.IsActive
    }
    return u.facultyRepo.UpdateFaculty(ctx, campusID, facultyID, updates)
}