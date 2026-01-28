package rest

import (
	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/domain/usecases"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type DepartmentHeadHandler struct {
	useCase *usecases.DepartmentHeadUseCase
}

func ProvideDepartmentHeadHandler(useCase *usecases.DepartmentHeadUseCase) *DepartmentHeadHandler {
	return &DepartmentHeadHandler{useCase: useCase}
}

// GET /api/department-head/requests
func (h *DepartmentHeadHandler) GetRequests(c *fiber.Ctx) error {
	userIDStr := c.Locals("user_id").(string)
	headID, _ := uuid.Parse(userIDStr)

	requests, err := h.useCase.GetRequestsForHead(c.Context(), headID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"data": requests})
}