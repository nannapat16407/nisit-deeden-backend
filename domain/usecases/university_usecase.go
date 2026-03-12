package usecases

import (
	"context"

	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/domain/repositories"
	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/domain/responses"
)

type UniversityUseCase struct {
	universityRepo repositories.UniversityRepository
}

func ProvideUniversityUseCase(universityRepo repositories.UniversityRepository) *UniversityUseCase {
	return &UniversityUseCase{universityRepo: universityRepo}
}


func (u *UniversityUseCase) GetDropdownData(ctx context.Context, campusID, facultyID int) (interface{}, error) {
    if campusID == 0 && facultyID == 0 {
        campuses, err := u.universityRepo.GetCampuses(ctx)
        if err != nil {
            return nil, err
        }
        res := make([]responses.CampusResponse, 0)
        for _, c := range campuses {
            res = append(res, responses.CampusResponse{CampusID: c.CampusID, CampusName: c.CampusName})
        }
        return res, nil
    }

    if campusID != 0 && facultyID == 0 {
        faculties, err := u.universityRepo.GetFacultiesByCampus(ctx, campusID)
        if err != nil {
            return nil, err
        }
        res := make([]responses.FacultyResponse, 0)
        for _, f := range faculties {
            res = append(res, responses.FacultyResponse{FacultyID: f.FacultyID, FacultyName: f.FacultyName})
        }
        return res, nil
    }

    depts, err := u.universityRepo.GetDepartmentsByFaculty(ctx, facultyID)
    if err != nil {
        return nil, err
    }
    res := make([]responses.DepartmentResponse, 0)
    for _, d := range depts {
        res = append(res, responses.DepartmentResponse{DepartmentID: d.DepartmentID, DepartmentName: d.DepartmentName})
    }
    return res, nil
}