package rest

import (
	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/domain/usecases"
	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/utils"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type DepartmentHeadHandler struct {
	useCase *usecases.DepartmentHeadUseCase
}

func ProvideDepartmentHeadHandler(useCase *usecases.DepartmentHeadUseCase) *DepartmentHeadHandler {
	return &DepartmentHeadHandler{useCase: useCase}
}

func (h *DepartmentHeadHandler) getUserID(c *fiber.Ctx) (uuid.UUID, error) {
	val := c.Locals("user_id")
	if val == nil {
		return uuid.Nil, fiber.NewError(fiber.StatusUnauthorized, "User context not found (Please check Token)")
	}

	switch v := val.(type) {
	case string:
		return uuid.Parse(v)
	case uuid.UUID:
		return v, nil
	default:
		return uuid.Nil, fiber.NewError(fiber.StatusInternalServerError, "Invalid User ID type")
	}
}

// GET /api/department-head/requests
func (h *DepartmentHeadHandler) GetRequests(c *fiber.Ctx) error {
    headID, err := h.getUserID(c)
    if err != nil {
        return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": err.Error()})
    }

    requests, err := h.useCase.GetRequestsForHead(c.Context(), headID)
    if err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
    }

    return c.JSON(fiber.Map{
        "message": "Fetched department requests successfully",
        "data":    utils.MapToDepartmentRequestResponses(requests), 
    })
}