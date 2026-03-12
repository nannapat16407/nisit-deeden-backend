package rest

import (
	"errors"

	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/domain/requests"
	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/domain/usecases"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type CommitteeHandler struct {
	committeeUseCase *usecases.CommitteeUseCase
}

func ProvideCommitteeHandler(committeeUseCase *usecases.CommitteeUseCase) *CommitteeHandler {
	return &CommitteeHandler{
		committeeUseCase: committeeUseCase,
	}
}

// GET /api/committee/requests
func (h *CommitteeHandler) GetPendingRequests(c *fiber.Ctx) error {
    userID, err := h.getUserID(c) 
    if err != nil {
        return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": err.Error()})
    }

    res, err := h.committeeUseCase.GetPendingApplications(c.UserContext(), userID)
    if err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
    }

    return c.Status(fiber.StatusOK).JSON(fiber.Map{
        "message": "ดึงข้อมูลคำร้องที่รอคณะกรรมการพิจารณาสินใจสำเร็จ",
        "data":    res,
    })
}

func (h *CommitteeHandler) getUserID(c *fiber.Ctx) (uuid.UUID, error) {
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

// POST /api/committee/applications/bulk-review
func (h *CommitteeHandler) BulkReview(c *fiber.Ctx) error {
    userID, err := h.getUserID(c)
    if err != nil {
        return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": err.Error()})
    }
    
    var req requests.BulkReviewRequest
    if err := c.BodyParser(&req); err != nil {
        return c.Status(400).JSON(fiber.Map{"error": "Invalid format"})
    }

    if err := h.committeeUseCase.BulkReviewApplications(c.UserContext(), userID, req); err != nil {
        return c.Status(500).JSON(fiber.Map{"error": err.Error()})
    }

    return c.JSON(fiber.Map{"message": "ดำเนินการประมวลผลคำร้องสำเร็จ"})
}