package rest

import (
	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/domain/requests"
	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/domain/usecases"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type SDHandler struct {
    useCase *usecases.SDUseCase
}

func ProvideSDHandler(useCase *usecases.SDUseCase) *SDHandler {
    return &SDHandler{useCase: useCase}
}

// POST /api/sd/periods
func (h *SDHandler) AdminCreatePeriod(c *fiber.Ctx) error {
    var req requests.CreatePeriodRequest
    if err := c.BodyParser(&req); err != nil {
        return c.Status(400).JSON(fiber.Map{"error": "Invalid input format"})
    }

    period, err := h.useCase.AdminCreatePeriod(c.Context(), req)
    if err != nil {
        return c.Status(500).JSON(fiber.Map{"error": err.Error()})
    }

    return c.Status(210).JSON(fiber.Map{
        "message": "Registration period created successfully",
        "data":    period,
    })
}

// GET /api/sd/periods
func (h *SDHandler) AdminGetAllPeriods(c *fiber.Ctx) error {
    periods, err := h.useCase.AdminGetAllPeriods(c.Context())
    if err != nil {
        return c.Status(500).JSON(fiber.Map{"error": err.Error()})
    }
    return c.JSON(fiber.Map{
        "data": periods,
    })
}

// POST /api/sd/awards
func (h *SDHandler) AdminCreateAward(c *fiber.Ctx) error {
    var req requests.CreateAwardRequest
    if err := c.BodyParser(&req); err != nil {
        return c.Status(400).JSON(fiber.Map{"error": "Invalid input format"})
    }

    award, err := h.useCase.AdminCreateAward(c.Context(), req)
    if err != nil {
        return c.Status(500).JSON(fiber.Map{"error": err.Error()})
    }

    return c.Status(201).JSON(fiber.Map{
        "message": "Award created successfully",
        "data":    award,
    })
}

// PUT /api/sd/periods/:id
func (h *SDHandler) AdminUpdatePeriod(c *fiber.Ctx) error {
    id, err := uuid.Parse(c.Params("id"))
    if err != nil {
        return c.Status(400).JSON(fiber.Map{"error": "Invalid ID format"})
    }
    var req requests.UpdatePeriodRequest
    if err := c.BodyParser(&req); err != nil {
        return c.Status(400).JSON(fiber.Map{"error": "Invalid body"})
    }
    if err := h.useCase.AdminUpdatePeriod(c.Context(), id, req); err != nil {
        return c.Status(500).JSON(fiber.Map{"error": err.Error()})
    }
    return c.JSON(fiber.Map{"message": "Period updated successfully"})
}

// DELETE /api/sd/periods/:id
func (h *SDHandler) AdminDeletePeriod(c *fiber.Ctx) error {
    id, err := uuid.Parse(c.Params("id"))
    if err != nil {
        return c.Status(400).JSON(fiber.Map{"error": "Invalid ID format"})
    }
    if err := h.useCase.AdminDeletePeriod(c.Context(), id); err != nil {
        return c.Status(500).JSON(fiber.Map{"error": err.Error()})
    }
    return c.Status(204).JSON(nil)
}

// PUT /api/sd/awards/:id
func (h *SDHandler) AdminUpdateAward(c *fiber.Ctx) error {
    id, err := uuid.Parse(c.Params("id"))
    if err != nil {
        return c.Status(400).JSON(fiber.Map{"error": "Invalid ID format"})
    }
    var req requests.UpdateAwardRequest
    if err := c.BodyParser(&req); err != nil {
        return c.Status(400).JSON(fiber.Map{"error": "Invalid body"})
    }
    if err := h.useCase.AdminUpdateAward(c.Context(), id, req); err != nil {
        return c.Status(500).JSON(fiber.Map{"error": err.Error()})
    }
    return c.JSON(fiber.Map{"message": "Award updated successfully"})
}

// DELETE /api/sd/awards/:id
func (h *SDHandler) AdminDeleteAward(c *fiber.Ctx) error {
    id, err := uuid.Parse(c.Params("id"))
    if err != nil {
        return c.Status(400).JSON(fiber.Map{"error": "Invalid ID format"})
    }
    if err := h.useCase.AdminDeleteAward(c.Context(), id); err != nil {
        return c.Status(500).JSON(fiber.Map{"error": err.Error()})
    }
    return c.Status(204).JSON(nil)
}