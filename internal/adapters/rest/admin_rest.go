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