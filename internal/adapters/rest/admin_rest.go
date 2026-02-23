package rest

import (
	"strconv"

	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/domain/requests"
	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/domain/usecases"
	"github.com/gofiber/fiber/v2"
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
    facultyID, err := strconv.Atoi(c.Params("facultyID"))
    if err != nil {
        return c.Status(400).JSON(fiber.Map{"error": "รหัสคณะไม่ถูกต้อง"})
    }

    var req requests.CreateDepartmentRequest
    if err := c.BodyParser(&req); err != nil {
        return c.Status(400).JSON(fiber.Map{"error": "ข้อมูลไม่ถูกต้อง"})
    }

    res, err := h.useCase.CreateDepartment(c.UserContext(), facultyID, req)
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