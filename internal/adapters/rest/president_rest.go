package rest

import (
	"errors"

	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/domain/usecases"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type PresidentHandler struct {
	useCase *usecases.PresidentUseCase
}

func ProvidePresidentHandler(useCase *usecases.PresidentUseCase) *PresidentHandler {
	return &PresidentHandler{useCase: useCase}
}

// GET /president/requests
func (h *PresidentHandler) GetPendingRequests(c *fiber.Ctx) error {
    userID, err := h.getUserID(c) 
    if err != nil {
        return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": err.Error()})
    }

    res, err := h.useCase.GetPendingApplications(c.UserContext(), userID)
    if err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
    }

    return c.Status(fiber.StatusOK).JSON(fiber.Map{
        "message": "ดึงข้อมูลคำร้องที่รอประธานพิจารณาสินใจสำเร็จ",
        "data":    res,
    })
}

func (h *PresidentHandler) getUserID(c *fiber.Ctx) (uuid.UUID, error) {
    userIDVal := c.Locals("user_id")
    if userIDVal == nil {
        return uuid.Nil, errors.New("unauthorized: user_id not found in context")
    }

    switch v := userIDVal.(type) {
    case string:
        return uuid.Parse(v)
    case uuid.UUID:
        return v, nil
    default:
        return uuid.Nil, errors.New("internal error: invalid user_id type")
    }
}