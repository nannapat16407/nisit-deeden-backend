package usecases

import (
	"context"
	"fmt"

	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/domain/models"
	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/domain/repositories"
	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/domain/requests"
	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/domain/responses"
	"github.com/google/uuid"
)

type AdminUseCase struct {
	campusRepo repositories.CampusRepository
	facultyRepo repositories.FacultyRepository
	deptRepo repositories.DepartmentRepository
    roleRepo repositories.RoleRepository
	userRepo repositories.UserRepository
}

func ProvideAdminUseCase(campusRepo repositories.CampusRepository, facultyRepo repositories.FacultyRepository, deptRepo repositories.DepartmentRepository, roleRepo repositories.RoleRepository, userRepo repositories.UserRepository) *AdminUseCase {
	return &AdminUseCase{
		campusRepo:  campusRepo,
		facultyRepo: facultyRepo,
		deptRepo:    deptRepo,
        roleRepo:    roleRepo,
		userRepo:    userRepo,
	}
}

func (u *AdminUseCase) CreateCampus(ctx context.Context, req requests.CreateCampusRequest) (responses.CampusResponse, error) {
    existingCampuses, err := u.campusRepo.FindAllCampuses(ctx)
    if err != nil {
        return responses.CampusResponse{}, err
    }

    nextID := u.findNextAvailableCampusID(existingCampuses)
    if nextID == -1 {
        return responses.CampusResponse{}, fmt.Errorf("วิทยาเขตเต็มแล้ว (จำกัดสูงสุด 9 แห่ง)")
    }

    campusModel := models.Campus{
        CampusID:   nextID,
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

func (u *AdminUseCase) findNextAvailableCampusID(existing []models.Campus) int {
    usedIDs := make(map[int]bool)
    for _, c := range existing {
        usedIDs[c.CampusID] = true
    }

    for i := 1; i <= 9; i++ {
        if !usedIDs[i] {
            return i
        }
    }
    return -1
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
	existingFaculties, err := u.facultyRepo.FindFacultiesByCampusID(ctx, req.CampusID)
    if err != nil {
        return responses.FacultyResponse{}, err
    }

    nextID := u.findNextAvailableFacultyID(existingFaculties)
    if nextID == -1 {
        return responses.FacultyResponse{}, fmt.Errorf("ไม่สามารถสร้างคณะเพิ่มได้เนื่องจากรหัส (01-99) เต็มแล้ว")
    }

    facultyModel := models.Faculty{
        CampusID:    req.CampusID,
        FacultyID:   nextID,
        FacultyName: req.FacultyName,
        IsActive:    true,
	}

	createdFaculty, err := u.facultyRepo.CreateFaculty(ctx, facultyModel)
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

func (u *AdminUseCase) findNextAvailableFacultyID(existing []models.Faculty) int {
    usedIDs := make(map[int]bool)
    for _, f := range existing {
        usedIDs[f.FacultyID] = true
    }

    for i := 1; i <= 99; i++ {
        if !usedIDs[i] {
            return i
        }
    }
    return -1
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

func (u *AdminUseCase) CreateDepartment(ctx context.Context, campusID int, facultyID int, req requests.CreateDepartmentRequest) (responses.DepartmentDetailResponse, error) {
    
    existingDepts, err := u.deptRepo.FindDepartmentsByFaculty(ctx, facultyID)
    if err != nil {
        return responses.DepartmentDetailResponse{}, err
    }

    nextID := u.findNextAvailableDepartmentID(existingDepts)
    if nextID == -1 {
        return responses.DepartmentDetailResponse{}, fmt.Errorf("ภาควิชาในคณะนี้เต็มแล้ว (01-99)")
    }

    faculty, err := u.facultyRepo.FindFacultyByID(ctx, campusID, facultyID)
    if err != nil {
        return responses.DepartmentDetailResponse{}, fmt.Errorf("ไม่พบข้อมูลคณะในวิทยาเขตที่ระบุ")
    }

    refID := fmt.Sprintf("%d%02d%02d", faculty.CampusID, faculty.FacultyID, nextID)

    deptModel := models.Department{
        FacultyID:      facultyID,
        DepartmentID:   nextID,
        RefID:          refID,
        DepartmentName: req.DepartmentName,
        IsActive:       true,
    }

    created, err := u.deptRepo.CreateDepartment(ctx, deptModel)
    if err != nil {
        return responses.DepartmentDetailResponse{}, err
    }

    return responses.DepartmentDetailResponse{
        CampusID:       faculty.CampusID, 
        FacultyID:      created.FacultyID,
        DepartmentID:   created.DepartmentID,
        RefID:          created.RefID,
        DepartmentName: created.DepartmentName,
        IsActive:       created.IsActive,
    }, nil
}

func (u *AdminUseCase) GetAllDepartmentsByFaculty(ctx context.Context, facultyID int) ([]responses.DepartmentDetailResponse, error) {
	depts, err := u.deptRepo.FindDepartmentsByFaculty(ctx, facultyID)
	if err != nil {
		return nil, err
	}

	var res []responses.DepartmentDetailResponse
	for _, d := range depts {
		campusID := d.Faculty.CampusID 

		refID := fmt.Sprintf("%d%02d%02d", d.Faculty.CampusID, d.FacultyID, d.DepartmentID)

		res = append(res, responses.DepartmentDetailResponse{
			CampusID:       campusID,
			FacultyID:      d.FacultyID,
			DepartmentID:   d.DepartmentID,
			DepartmentName: d.DepartmentName,
			IsActive:       d.IsActive,
			RefID:          refID,
		})
	}
	return res, nil
}

func (u *AdminUseCase) GetDepartmentByID(ctx context.Context, facultyID, deptID int) (*responses.DepartmentDetailResponse, error) {
    d, err := u.deptRepo.FindDepartmentByID(ctx, facultyID, deptID)
    if err != nil {
        return nil, err
    }

    refID := fmt.Sprintf("%d%02d%02d", d.Faculty.CampusID, d.FacultyID, d.DepartmentID)

    return &responses.DepartmentDetailResponse{
        CampusID:       d.Faculty.CampusID,
        FacultyID:      d.FacultyID,
        DepartmentID:   d.DepartmentID,
        DepartmentName: d.DepartmentName,
        IsActive:       d.IsActive,
        RefID:          refID,
    }, nil
}

func (u *AdminUseCase) UpdateDepartment(ctx context.Context, facultyID, deptID int, req requests.UpdateDepartmentRequest) error {
	dept, err := u.deptRepo.FindDepartmentByID(ctx, facultyID, deptID)
	if err != nil {
		return err
	}

	if req.DepartmentName != nil {
		dept.DepartmentName = *req.DepartmentName
	}
	if req.IsActive != nil {
		dept.IsActive = *req.IsActive
	}

	_, err = u.deptRepo.UpdateDepartment(ctx, *dept)
	return err
}

func (u *AdminUseCase) findNextAvailableDepartmentID(existing []models.Department) int {
	used := make(map[int]bool)
	for _, d := range existing {
		used[d.DepartmentID] = true
	}
	for i := 1; i <= 99; i++ {
		if !used[i] {
			return i
		}
	}
	return -1
}

func (u *AdminUseCase) CreateRole(ctx context.Context, req requests.CreateRoleRequest) (responses.RoleResponse, error) {
	if err := u.validateRefIDConsistency(req.RefType, req.RefID); err != nil {
		return responses.RoleResponse{}, err
	}

	roleModel := &models.Role{
		RoleID:   uuid.New(),
		RoleName: req.RoleName,
		RefType:  req.RefType,
		RefID:    req.RefID,
	}

	if err := u.roleRepo.Create(ctx, roleModel); err != nil {
		return responses.RoleResponse{}, err
	}

	return responses.RoleResponse{
		RoleID:   roleModel.RoleID,
		RoleName: roleModel.RoleName,
		RefType:  roleModel.RefType,
		RefID:    roleModel.RefID,
	}, nil
}

func (u *AdminUseCase) GetAllRoles(ctx context.Context) ([]responses.RoleResponse, error) {
	roles, err := u.roleRepo.FindAll(ctx)
	if err != nil {
		return nil, err
	}

	var res []responses.RoleResponse
	for _, r := range roles {
		res = append(res, responses.RoleResponse{
			RoleID:   r.RoleID,
			RoleName: r.RoleName,
			RefType:  r.RefType,
			RefID:    r.RefID,
		})
	}
	return res, nil
}

func (u *AdminUseCase) GetRoleByID(ctx context.Context, refType models.RefType, refID string, roleID uuid.UUID) (*responses.RoleResponse, error) {
	r, err := u.roleRepo.FindByID(ctx, refType, refID, roleID)
	if err != nil {
		return nil, fmt.Errorf("ไม่พบข้อมูลสิทธิ์ที่ระบุ")
	}

	return &responses.RoleResponse{
		RoleID:   r.RoleID,
		RoleName: r.RoleName,
		RefType:  r.RefType,
		RefID:    r.RefID,
	}, nil
}

func (u *AdminUseCase) UpdateRole(ctx context.Context, refType models.RefType, refID string, roleID uuid.UUID, req requests.UpdateRoleRequest) error {
	role, err := u.roleRepo.FindByID(ctx, refType, refID, roleID)
	if err != nil {
		return err
	}

	if req.RoleName != nil {
		role.RoleName = *req.RoleName
	}

	return u.roleRepo.Update(ctx, refType, refID, roleID, role)
}

func (u *AdminUseCase) DeleteRole(ctx context.Context, refType models.RefType, refID string, roleID uuid.UUID) error {
	return u.roleRepo.Delete(ctx, refType, refID, roleID)
}

func (u *AdminUseCase) validateRefIDConsistency(refType models.RefType, refID string) error {
	if len(refID) != 5 {
		return fmt.Errorf("รหัสอ้างอิง (RefID) ต้องมีความยาว 5 หลัก")
	}

	switch refType {
	case models.RefCampus:
		if refID[1:] != "0000" {
			return fmt.Errorf("รหัสระดับวิทยาเขตต้องลงท้ายด้วย 0000 (เช่น 10000)")
		}
	case models.RefFaculty:
		if refID[3:] != "00" {
			return fmt.Errorf("รหัสระดับคณะต้องลงท้ายด้วย 00 (เช่น 11000)")
		}
	}
	return nil
}

func (u *AdminUseCase) CreateUser(ctx context.Context, req requests.CreateUserRequest) (responses.UserResponse, error) {
	exists, err := u.userRepo.ExistsByUsernameOrEmail(ctx, req.Username, req.Email)
	if err != nil {
		return responses.UserResponse{}, err
	}
	if exists {
		return responses.UserResponse{}, fmt.Errorf("ชื่อผู้ใช้งานหรืออีเมลนี้ถูกใช้งานแล้ว")
	}

	if err := u.validateRefIDConsistency(req.RefType, req.RefID); err != nil {
		return responses.UserResponse{}, err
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

	if err := u.userRepo.Create(ctx, newUser); err != nil {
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

func (u *AdminUseCase) UpdateUser(ctx context.Context, userID uuid.UUID, req requests.UpdateUserRequest) error {
	existingUser, err := u.userRepo.GetUserByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("ไม่พบข้อมูลผู้ใช้งาน")
	}

	newRefType := existingUser.RefType
	if req.RefType != nil {
		newRefType = *req.RefType
	}

	if req.RefID != nil {
		if err := u.validateRefIDConsistency(newRefType, *req.RefID); err != nil {
			return err
		}
	}

	return u.userRepo.Update(ctx, userID, req)
}

func (u *AdminUseCase) GetAllUsers(ctx context.Context, page, limit int, refID string) ([]responses.UserResponse, int64, error) {
    offset := (page - 1) * limit
    
    users, total, err := u.userRepo.FindAll(ctx, offset, limit, refID)
    if err != nil {
        return nil, 0, err
    }

    var res []responses.UserResponse
    for _, user := range users {
        res = append(res, responses.UserResponse{
            UserID:      user.UserID,
            Username:    user.Username,
            Email:       user.Email,
            Prefix:      user.Prefix,
            Fname:       user.Fname,
            Lname:       user.Lname,
            RefType:     user.RefType,
            RefID:       user.RefID,
            RoleName:    user.Role.RoleName,
            DateOfBirth: user.DateOfBirth,
            ProfileURL:  user.ProfileURL,
        })
    }
    return res, total, nil
}

func (u *AdminUseCase) GetUserByID(ctx context.Context, userID uuid.UUID) (responses.UserResponse, error) {
    user, err := u.userRepo.FindByID(ctx, userID)
    if err != nil {
        return responses.UserResponse{}, fmt.Errorf("ไม่พบข้อมูลผู้ใช้งาน: %w", err)
    }

    return responses.UserResponse{
        UserID:      user.UserID,
        Username:    user.Username,
        Email:       user.Email,
        Prefix:      user.Prefix,
        Fname:       user.Fname,
        Lname:       user.Lname,
        RefType:     user.RefType,
        RefID:       user.RefID,
        RoleName:    user.Role.RoleName,
        DateOfBirth: user.DateOfBirth,
        ProfileURL:  user.ProfileURL,
    }, nil
}

func (u *AdminUseCase) DeleteUser(ctx context.Context, userID uuid.UUID) error {
    _, err := u.userRepo.FindByID(ctx, userID)
    if err != nil {
        return fmt.Errorf("ไม่พบผู้ใช้งานที่ต้องการลบ")
    }

    return u.userRepo.Delete(ctx, userID)
}