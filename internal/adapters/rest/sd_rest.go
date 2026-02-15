package rest

import (
	"strconv"

	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/domain/requests"
	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/domain/usecases"
	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/utils"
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

// POST /api/sd/awards
func (h *SDHandler) AdminCreateAward(c *fiber.Ctx) error {
    campusID, _ := strconv.Atoi(c.FormValue("campus_id"))
    periodID, _ := uuid.Parse(c.FormValue("period_id"))
    
    req := requests.CreateAwardRequest{
        CampusID:        campusID,
        AwardType:       c.FormValue("award_type"),
        AwardName:       c.FormValue("award_name"),
        Description:     c.FormValue("description"),
        RequirementJSON: c.FormValue("requirement_json"),
        PeriodID:        periodID,
    }

    file, err := c.FormFile("template_file")
    if err == nil {
        req.TemplateFile = file
    }

    award, err := h.useCase.AdminCreateAward(c.UserContext(), req)
    if err != nil {
        return c.Status(500).JSON(fiber.Map{"error": err.Error()})
    }

    return c.Status(201).JSON(fiber.Map{
        "message": "Award created successfully",
        "data":    utils.MapToAdminAwardResponse(award),
    })
}


// PUT /api/sd/awards/:id
func (h *SDHandler) AdminUpdateAward(c *fiber.Ctx) error {
    id, err := uuid.Parse(c.Params("id"))
    if err != nil {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "รูปแบบ ID ไม่ถูกต้อง"})
    }

    isActive := c.FormValue("is_active") == "true"
    
    req := requests.UpdateAwardRequest{
        AwardType:       c.FormValue("award_type"),
        AwardName:       c.FormValue("award_name"),
        IsActive:        isActive,
        Description:     c.FormValue("description"),
        RequirementJSON: c.FormValue("requirement_json"),
    }

    file, _ := c.FormFile("template_file")
    req.TemplateFile = file

    updatedAward, err := h.useCase.AdminUpdateAward(c.UserContext(), id, req)
    if err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
    }

    return c.JSON(fiber.Map{
        "message": "Award updated successfully",
        "data":    utils.MapToAdminAwardResponse(updatedAward),
    })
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

// GET /api/announcements (Public)
func (h *SDHandler) GetPublicAnnouncements(c *fiber.Ctx) error {
    userIDVal := c.Locals("user_id")
    if userIDVal == nil {
        res, err := h.useCase.GetPublicAnnouncements(c.UserContext(), uuid.Nil)
        if err != nil {
            return c.Status(500).JSON(fiber.Map{"error": err.Error()})
        }
        return c.JSON(fiber.Map{"data": res})
    }

    var userID uuid.UUID
    var err error

    switch v := userIDVal.(type) {
    case string:
        userID, err = uuid.Parse(v)
    case uuid.UUID:
        userID = v
    default:
        return c.Status(500).JSON(fiber.Map{"error": "ข้อมูลผู้ใช้งานไม่ถูกต้อง"})
    }

    if err != nil {
        return c.Status(500).JSON(fiber.Map{"error": "รูปแบบ ID ไม่ถูกต้อง"})
    }

    res, err := h.useCase.GetPublicAnnouncements(c.UserContext(), userID)
    if err != nil {
        return c.Status(500).JSON(fiber.Map{"error": err.Error()})
    }

    return c.JSON(fiber.Map{"message": "ดึงข้อมูลประกาศสำเร็จ", "data": res})
}

// POST /api/sd/announcements
func (h *SDHandler) CreateAnnouncement(c *fiber.Ctx) error {
    var req requests.CreateAnnouncementRequest
    if err := c.BodyParser(&req); err != nil {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "ข้อมูลไม่ถูกต้อง"})
    }

    err := h.useCase.CreateAnnouncement(c.UserContext(), req)
    if err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
    }
    return c.Status(fiber.StatusCreated).JSON(fiber.Map{"message": "สร้างประกาศประชาสัมพันธ์สำเร็จ"})
}

// PUT /api/sd/announcements/:id
func (h *SDHandler) UpdateAnnouncement(c *fiber.Ctx) error {
    id, err := uuid.Parse(c.Params("id"))
    if err != nil {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "ID ไม่ถูกต้อง"})
    }

    var req requests.UpdateAnnouncementRequest
    if err := c.BodyParser(&req); err != nil {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "ข้อมูลไม่ถูกต้อง"})
    }

    err = h.useCase.UpdateAnnouncement(c.UserContext(), id, req)
    if err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
    }
    return c.JSON(fiber.Map{"message": "แก้ไขประกาศเรียบร้อยแล้ว"})
}

// DELETE /api/sd/announcements/:id
func (h *SDHandler) DeleteAnnouncement(c *fiber.Ctx) error {
    id, err := uuid.Parse(c.Params("id"))
    if err != nil {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "ID ไม่ถูกต้อง"})
    }

    if err := h.useCase.DeleteAnnouncement(c.UserContext(), id); err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
    }
    return c.JSON(fiber.Map{"message": "ลบประกาศเรียบร้อยแล้ว"})
}