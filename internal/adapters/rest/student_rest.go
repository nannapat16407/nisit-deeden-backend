package rest

import (
	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/domain/requests"
	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/domain/usecases"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type StudentHandler struct {
	useCase *usecases.StudentUseCase
}

func ProvideStudentHandler(useCase *usecases.StudentUseCase) *StudentHandler {
	return &StudentHandler{useCase: useCase}
}

func (h *StudentHandler) getUserID(c *fiber.Ctx) (uuid.UUID, error) {
	val := c.Locals("user_id")
	if val == nil {
		return uuid.Nil, fiber.NewError(fiber.StatusUnauthorized, "User context not found")
	}

	switch v := val.(type) {
	case string:
		id, err := uuid.Parse(v)
		if err != nil {
			return uuid.Nil, fiber.NewError(fiber.StatusBadRequest, "Invalid User ID format")
		}
		return id, nil
	case uuid.UUID:
		return v, nil
	default:
		return uuid.Nil, fiber.NewError(fiber.StatusInternalServerError, "Invalid User ID type")
	}
}

// GET /api/student/awards
func (h *StudentHandler) GetAwards(c *fiber.Ctx) error {
    userID, err := h.getUserID(c)
    if err != nil {
        return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": err.Error()})
    }

    awards, err := h.useCase.GetAvailableAwards(c.Context(), userID)
    if err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
    }

    return c.JSON(fiber.Map{
        "message": "Fetched available awards for your campus",
        "data":    awards,
    })
}

// POST /api/student/apply
func (h *StudentHandler) CreateApplication(c *fiber.Ctx) error {
	userID, err := h.getUserID(c)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": err.Error()})
	}

	var req requests.CreateApplicationRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	if req.AwardID == uuid.Nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "award_id is required"})
	}

	result, err := h.useCase.SubmitApplication(c.Context(), userID, req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "Application submitted successfully",
		"data":    result,
	})
}

// GET /api/student/my-requests
func (h *StudentHandler) GetMyRequests(c *fiber.Ctx) error {
	userID, err := h.getUserID(c)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": err.Error()})
	}

	results, err := h.useCase.GetMyApplications(c.Context(), userID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"data": results})
}