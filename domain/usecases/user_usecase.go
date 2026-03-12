package usecases

import (
	"context"
	"fmt"
	"strconv"

	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/domain/models"
	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/domain/requests"
	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/domain/responses"
	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/internal/adapters/repositories/psql"
	"github.com/google/uuid"
)

type UserUseCase struct {
	repo *psql.UserRepository
	campusRepo *psql.CampusRepository
	facultyRepo *psql.FacultyRepository
	deptRepo *psql.DepartmentRepository
}

func ProvideUserUseCase(repo *psql.UserRepository, campusRepo *psql.CampusRepository, facultyRepo *psql.FacultyRepository, deptRepo *psql.DepartmentRepository) *UserUseCase {
	return &UserUseCase{repo: repo, campusRepo: campusRepo, facultyRepo: facultyRepo, deptRepo: deptRepo}
}

// CreateUser
func (u *UserUseCase) CreateUser(ctx context.Context, req requests.CreateUserRequest) (responses.UserResponse, error) {
	exists, err := u.repo.ExistsByUsernameOrEmail(ctx, req.Username, req.Email)
	if err != nil {
		return responses.UserResponse{}, err
	}
	if exists {
		return responses.UserResponse{}, fmt.Errorf("ชื่อผู้ใช้งานหรืออีเมลนี้ถูกใช้งานแล้ว")
	}

	newUser := &models.User{
		UserID:       uuid.New(),
		RefType:      req.RefType,
		RoleID:       req.RoleID,
		RefID:        req.RefID,
		Username:     req.Username,
		Prefix:       req.Prefix,
		Fname:        req.Fname,
		Lname:        req.Lname,
		Email:        req.Email,
		DateOfBirth:  req.DateOfBirth,
		ProfileURL:   req.ProfileURL,
		AuthProvider: "GOOGLE",
		Password:     "AUTH_VIA_GOOGLE",
	}

	if err := u.repo.Create(ctx, newUser); err != nil {
		return responses.UserResponse{}, err
	}

	return responses.UserResponse{
		UserID:      newUser.UserID,
		Username:    newUser.Username,
		Fname:       newUser.Fname,
		Lname:       newUser.Lname,
		Email:       newUser.Email,
		RefType:     newUser.RefType,
		RefID:       newUser.RefID,
	}, nil
}

func (u *UserUseCase) GetAllUsers(ctx context.Context) ([]models.User, error) {
	return u.repo.GetAllUsers(ctx)
}

func (u *UserUseCase) GetUser(ctx context.Context, id uuid.UUID) (*models.User, error) {
	return u.repo.GetUserByID(ctx, id)
}

func (u *UserUseCase) UpdateUser(ctx context.Context, user *models.User) error {
	return u.repo.UpdateUser(ctx, user)
}

func (u *UserUseCase) DeleteUser(ctx context.Context, id uuid.UUID) error {
	return u.repo.DeleteUser(ctx, id)
}

func (u *UserUseCase) GetUserProfile(ctx context.Context, userID uuid.UUID) (*responses.UserProfileResponse, error) {
    user, err := u.repo.FindByID(ctx, userID)
    if err != nil {
        return nil, err
    }

    res := &responses.UserProfileResponse{
		UserID:   user.UserID,
        Prefix:   user.Prefix,
        Username: user.Username,
        Fname:    user.Fname,
        Lname:    user.Lname,
        Email:    user.Email,
    }

    if len(user.RefID) == 5 {
        campusID, _ := strconv.Atoi(string(user.RefID[0]))
        facultyID, _ := strconv.Atoi(user.RefID[1:3])
        deptID, _ := strconv.Atoi(user.RefID[3:5])

        campus, _ := u.campusRepo.FindCampusByID(ctx, campusID)
        if campus != nil {
            res.CampusName = campus.CampusName
        }

        if user.RefType == models.RefFaculty || user.RefType == models.RefDepartment {
            faculty, err := u.facultyRepo.FindFacultyByID(ctx, campusID, facultyID)
            if err == nil {
                res.FacultyName = &faculty.FacultyName
            }
        }

        if user.RefType == models.RefDepartment {
            dept, err := u.deptRepo.FindDepartmentByID(ctx, facultyID, deptID)
            if err == nil {
                res.DepartmentName = &dept.DepartmentName
            }
        }
    }

    return res, nil
}