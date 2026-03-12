package rest

import (
	"math"
	"strconv"

	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/domain/models"
	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/domain/requests"
	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/domain/usecases"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type AdminHandler struct {
	useCase *usecases.AdminUseCase
}

func ProvideAdminHandler(useCase *usecases.AdminUseCase) *AdminHandler {
	return &AdminHandler{useCase: useCase}
}

// CreateCampus: POST /api/admin/campus
func (h *AdminHandler) CreateCampus(c *fiber.Ctx) error {
	var req requests.CreateCampusRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "ข้อมูลไม่ถูกต้อง"})
	}

	res, err := h.useCase.CreateCampus(c.UserContext(), req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(fiber.StatusCreated).JSON(res)
}

// GetAllCampuses: GET /api/admin/campus
func (h *AdminHandler) GetAllCampuses(c *fiber.Ctx) error {
	res, err := h.useCase.GetAllCampuses(c.UserContext())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(res)
}

// GetCampusByID: GET /api/admin/campus/:id
func (h *AdminHandler) GetCampusByID(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "ID ต้องเป็นตัวเลข"})
	}

	res, err := h.useCase.GetCampusByID(c.UserContext(), id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "ไม่พบวิทยาเขตที่ระบุ"})
	}
	return c.JSON(res)
}

// PatchCampus: PATCH /api/admin/campus/:id
func (h *AdminHandler) PatchCampus(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "ID ต้องเป็นตัวเลข"})
	}

	var req requests.UpdateCampusRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "ข้อมูลไม่ถูกต้อง"})
	}

	if err := h.useCase.UpdateCampus(c.UserContext(), id, req); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "อัปเดตข้อมูลวิทยาเขตสำเร็จ"})
}

// CreateFaculty: POST /api/admin/faculty
func (h *AdminHandler) CreateFaculty(c *fiber.Ctx) error {
    var req requests.CreateFacultyRequest
    if err := c.BodyParser(&req); err != nil {
        return c.Status(400).JSON(fiber.Map{"error": "ข้อมูลไม่ถูกต้อง"})
    }

    res, err := h.useCase.CreateFaculty(c.UserContext(), req)
    if err != nil {
        return c.Status(500).JSON(fiber.Map{"error": err.Error()})
    }
    return c.Status(201).JSON(res)
}

// GetAllFacultiesByCampusID: GET /api/admin/campus/:campusID/faculties
func (h *AdminHandler) GetAllFacultiesByCampusID(c *fiber.Ctx) error {
    campusID, _ := strconv.Atoi(c.Params("campusID"))
    
    res, err := h.useCase.GetAllFacultiesByCampusID(c.UserContext(), campusID)
    if err != nil {
        return c.Status(500).JSON(fiber.Map{"error": err.Error()})
    }
    return c.JSON(res)
}

// GetFacultyByID: GET /api/admin/campus/:campusID/faculty/:facultyID
func (h *AdminHandler) GetFacultyByID(c *fiber.Ctx) error {
    campusID, _ := strconv.Atoi(c.Params("campusID"))
    facultyID, _ := strconv.Atoi(c.Params("facultyID"))

    res, err := h.useCase.GetFacultyByID(c.UserContext(), campusID, facultyID)
    if err != nil {
        return c.Status(404).JSON(fiber.Map{"error": "ไม่พบข้อมูลคณะ"})
    }
    return c.JSON(res)
}

// PatchFaculty: PATCH /api/admin/campus/:campusID/faculty/:facultyID
func (h *AdminHandler) PatchFaculty(c *fiber.Ctx) error {
    campusID, _ := strconv.Atoi(c.Params("campusID"))
    facultyID, _ := strconv.Atoi(c.Params("facultyID"))

    var req requests.UpdateFacultyRequest
    if err := c.BodyParser(&req); err != nil {
        return c.Status(400).JSON(fiber.Map{"error": "ข้อมูลไม่ถูกต้อง"})
    }

    if err := h.useCase.UpdateFaculty(c.UserContext(), campusID, facultyID, req); err != nil {
        return c.Status(500).JSON(fiber.Map{"error": err.Error()})
    }
    return c.JSON(fiber.Map{"message": "อัปเดตข้อมูลคณะสำเร็จ"})
}

// CreateDepartment: POST /api/admin/faculty/:facultyID/department
func (h *AdminHandler) CreateDepartment(c *fiber.Ctx) error {
    campusID, _ := strconv.Atoi(c.Params("campusID"))
    facultyID, _ := strconv.Atoi(c.Params("facultyID"))

    var req requests.CreateDepartmentRequest
    if err := c.BodyParser(&req); err != nil {
        return c.Status(400).JSON(fiber.Map{"error": "ข้อมูลไม่ถูกต้อง"})
    }

    res, err := h.useCase.CreateDepartment(c.UserContext(), campusID, facultyID, req)
    if err != nil {
        return c.Status(500).JSON(fiber.Map{"error": err.Error()})
    }
    return c.Status(201).JSON(res)
}

// GetAllDepartmentsByFaculty: GET /api/admin/faculty/:facultyID/departments
func (h *AdminHandler) GetAllDepartmentsByFaculty(c *fiber.Ctx) error {
    facultyID, _ := strconv.Atoi(c.Params("facultyID"))

    res, err := h.useCase.GetAllDepartmentsByFaculty(c.UserContext(), facultyID)
    if err != nil {
        return c.Status(500).JSON(fiber.Map{"error": err.Error()})
    }

    return c.JSON(res)
}

// GetDepartmentByID: GET /api/admin/faculty/:facultyID/department/:deptID
func (h *AdminHandler) GetDepartmentByID(c *fiber.Ctx) error {
    facultyID, _ := strconv.Atoi(c.Params("facultyID"))
    deptID, _ := strconv.Atoi(c.Params("deptID"))

    res, err := h.useCase.GetDepartmentByID(c.UserContext(), facultyID, deptID)
    if err != nil {
        return c.Status(404).JSON(fiber.Map{"error": "ไม่พบข้อมูลภาควิชา"})
    }

    return c.JSON(res)
}

// PatchDepartment: PATCH /api/admin/faculty/:facultyID/department/:deptID
func (h *AdminHandler) PatchDepartment(c *fiber.Ctx) error {
    facultyID, _ := strconv.Atoi(c.Params("facultyID"))
    deptID, _ := strconv.Atoi(c.Params("deptID"))

    var req requests.UpdateDepartmentRequest
    if err := c.BodyParser(&req); err != nil {
        return c.Status(400).JSON(fiber.Map{"error": "ข้อมูลไม่ถูกต้อง"})
    }

    err := h.useCase.UpdateDepartment(c.UserContext(), facultyID, deptID, req)
    if err != nil {
        return c.Status(500).JSON(fiber.Map{"error": err.Error()})
    }

    return c.JSON(fiber.Map{"message": "อัปเดตข้อมูลภาควิชาสำเร็จ"})
}

// CreateRole: POST /api/admin/role
func (h *AdminHandler) CreateRole(c *fiber.Ctx) error {
	var req requests.CreateRoleRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "ข้อมูลไม่ถูกต้อง"})
	}

	res, err := h.useCase.CreateRole(c.UserContext(), req)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(201).JSON(res)
}

// GetAllRoles: GET /api/admin/roles
func (h *AdminHandler) GetAllRoles(c *fiber.Ctx) error {
	res, err := h.useCase.GetAllRoles(c.UserContext())
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(res)
}

// GetRoleByID: GET /api/admin/role/:refType/:refID/:roleID
func (h *AdminHandler) GetRoleByID(c *fiber.Ctx) error {
	refType := models.RefType(c.Params("refType"))
	refID := c.Params("refID")
	roleID, err := uuid.Parse(c.Params("roleID"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Role ID ไม่ถูกต้อง"})
	}

	res, err := h.useCase.GetRoleByID(c.UserContext(), refType, refID, roleID)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(res)
}

// UpdateRole: PATCH /api/admin/role/:refType/:refID/:roleID
func (h *AdminHandler) UpdateRole(c *fiber.Ctx) error {
	refType := models.RefType(c.Params("refType"))
	refID := c.Params("refID")
	roleID, _ := uuid.Parse(c.Params("roleID"))

	var req requests.UpdateRoleRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "ข้อมูลไม่ถูกต้อง"})
	}

	err := h.useCase.UpdateRole(c.UserContext(), refType, refID, roleID, req)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "อัปเดตสิทธิ์สำเร็จ"})
}

// DeleteRole: DELETE /api/admin/role/:refType/:refID/:roleID
func (h *AdminHandler) DeleteRole(c *fiber.Ctx) error {
	refType := models.RefType(c.Params("refType"))
	refID := c.Params("refID")
	roleID, _ := uuid.Parse(c.Params("roleID"))

	err := h.useCase.DeleteRole(c.UserContext(), refType, refID, roleID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(204).Send(nil)
}

// CreateUser: POST /api/admin/user
func (h *AdminHandler) CreateUser(c *fiber.Ctx) error {
	var req requests.CreateUserRequest

	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "รูปแบบข้อมูลไม่ถูกต้อง",
			"details": err.Error(),
		})
	}

	res, err := h.useCase.CreateUser(c.UserContext(), req)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(201).JSON(res)
}

// UpdateUser: PATCH /api/admin/user/:userID
func (h *AdminHandler) UpdateUser(c *fiber.Ctx) error {
	userID, err := uuid.Parse(c.Params("userID"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "User ID ไม่ถูกต้อง"})
	}

	var req requests.UpdateUserRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "ข้อมูลไม่ถูกต้อง"})
	}

	if err := h.useCase.UpdateUser(c.UserContext(), userID, req); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "อัปเดตข้อมูลผู้ใช้งานสำเร็จ"})
}

// GetAllUsers: GET /api/admin/users?page=1&limit=10&ref_id=110
func (h *AdminHandler) GetAllUsers(c *fiber.Ctx) error {
    page, _ := strconv.Atoi(c.Query("page", "1"))
    limit, _ := strconv.Atoi(c.Query("limit", "10"))
    refID := c.Query("ref_id", "")

    res, total, err := h.useCase.GetAllUsers(c.UserContext(), page, limit, refID)
    if err != nil {
        return c.Status(500).JSON(fiber.Map{"error": err.Error()})
    }

    return c.JSON(fiber.Map{
        "data":       res,
        "total":      total,
        "page":       page,
        "last_page":  math.Ceil(float64(total) / float64(limit)),
    })
}

// GetUserByID: GET /api/admin/user/:userID
func (h *AdminHandler) GetUserByID(c *fiber.Ctx) error {
    userID, err := uuid.Parse(c.Params("userID"))
    if err != nil {
        return c.Status(400).JSON(fiber.Map{"error": "ID ไม่ถูกต้อง"})
    }

    user, err := h.useCase.GetUserByID(c.UserContext(), userID)
    if err != nil {
        return c.Status(404).JSON(fiber.Map{"error": "ไม่พบผู้ใช้งาน"})
    }

    return c.JSON(user)
}