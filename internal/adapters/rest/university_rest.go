package rest

import (
	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/domain/usecases"
	"github.com/gofiber/fiber/v2"
)

type UniversityHandler struct {
	useCase *usecases.UniversityUseCase
}

func ProvideUniversityHandler(useCase *usecases.UniversityUseCase) *UniversityHandler {
	return &UniversityHandler{useCase: useCase}
}

// GET /api/public/university-structure
func (h *UniversityHandler) GetStructure(c *fiber.Ctx) error {
    campusID := c.QueryInt("campus_id", 0)
    facultyID := c.QueryInt("faculty_id", 0)

    data, err := h.useCase.GetDropdownData(c.UserContext(), campusID, facultyID)
    if err != nil {
        return c.Status(500).JSON(fiber.Map{"error": err.Error()})
    }

    return c.JSON(fiber.Map{
        "message": "Fetched structure successfully",
        "data":    data,
    })
}