package rest

import (
	"errors"

	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/domain/requests"
	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/domain/usecases"
	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/utils"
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
func (h *SDHandler) CreatePeriod(c *fiber.Ctx) error {
    userID, err := h.getUserID(c)
    if err != nil {
        return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": err.Error()})
    }

    var req requests.CreatePeriodRequest
    if err := c.BodyParser(&req); err != nil {
        return c.Status(400).JSON(fiber.Map{"error": "Invalid input format"})
    }

    period, err := h.useCase.CreatePeriod(c.UserContext(), userID, req)
    if err != nil {
        return c.Status(500).JSON(fiber.Map{"error": err.Error()})
    }

    return c.Status(201).JSON(fiber.Map{
        "message": "Registration period created successfully",
        "data":    period,
    })
}

// GET /api/sd/periods
func (h *SDHandler) GetAllPeriods(c *fiber.Ctx) error {
    userID, err := h.getUserID(c)
    if err != nil {
        return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": err.Error()})
    }

    periods, err := h.useCase.GetAllPeriods(c.Context(), userID)
    if err != nil {
        return c.Status(500).JSON(fiber.Map{"error": err.Error()})
    }
    return c.JSON(fiber.Map{
        "data": periods,
    })
}

// PUT /api/sd/periods/:id
func (h *SDHandler) UpdatePeriod(c *fiber.Ctx) error {
    id, err := uuid.Parse(c.Params("id"))
    if err != nil {
        return c.Status(400).JSON(fiber.Map{"error": "Invalid ID format"})
    }
    var req requests.UpdatePeriodRequest
    if err := c.BodyParser(&req); err != nil {
        return c.Status(400).JSON(fiber.Map{"error": "Invalid body"})
    }
    if err := h.useCase.UpdatePeriod(c.Context(), id, req); err != nil {
        return c.Status(500).JSON(fiber.Map{"error": err.Error()})
    }
    return c.JSON(fiber.Map{"message": "Period updated successfully"})
}

// DELETE /api/sd/periods/:id
func (h *SDHandler) DeletePeriod(c *fiber.Ctx) error {
    id, err := uuid.Parse(c.Params("id"))
    if err != nil {
        return c.Status(400).JSON(fiber.Map{"error": "Invalid ID format"})
    }
    if err := h.useCase.DeletePeriod(c.Context(), id); err != nil {
        return c.Status(500).JSON(fiber.Map{"error": err.Error()})
    }
    return c.Status(204).JSON(nil)
}

// POST /api/sd/awards
func (h *SDHandler) CreateAward(c *fiber.Ctx) error {
    userID, err := h.getUserID(c)
    if err != nil {
        return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": err.Error()})
    }

    periodID, _ := uuid.Parse(c.FormValue("period_id"))
    req := requests.CreateAwardRequest{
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

    award, err := h.useCase.CreateAward(c.UserContext(), userID, req)
    if err != nil {
        return c.Status(500).JSON(fiber.Map{"error": err.Error()})
    }

    return c.Status(201).JSON(fiber.Map{
        "message": "Award created successfully",
        "data":    utils.MapToSDAwardResponse(award),
    })
}


// PUT /api/sd/awards/:id
func (h *SDHandler) UpdateAward(c *fiber.Ctx) error {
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

    updatedAward, err := h.useCase.UpdateAward(c.UserContext(), id, req)
    if err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
    }

    return c.JSON(fiber.Map{
        "message": "Award updated successfully",
        "data":    utils.MapToSDAwardResponse(updatedAward),
    })
}

// DELETE /api/sd/awards/:id
func (h *SDHandler) DeleteAward(c *fiber.Ctx) error {
    id, err := uuid.Parse(c.Params("id"))
    if err != nil {
        return c.Status(400).JSON(fiber.Map{"error": "Invalid ID format"})
    }
    if err := h.useCase.DeleteAward(c.Context(), id); err != nil {
        return c.Status(500).JSON(fiber.Map{"error": err.Error()})
    }
    return c.Status(204).JSON(nil)
}

// GET /api/announcements (Public)
func (h *SDHandler) GetPublicAnnouncements(c *fiber.Ctx) error {
    userID, err := h.getUserID(c)
    if err != nil {
        return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": err.Error()})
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

func (h *SDHandler) getUserID(c *fiber.Ctx) (uuid.UUID, error) {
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

// GET /api/sd/requests
func (h *SDHandler) GetPendingApplications(c *fiber.Ctx) error {
    userID, err := h.getUserID(c)
    if err != nil {
        return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": err.Error()})
    }

    res, err := h.useCase.GetPendingSDApplications(c.UserContext(), userID)
    if err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
    }

    return c.JSON(fiber.Map{
        "message": "ดึงรายการใบสมัครที่รอตรวจสอบสำเร็จ",
        "data":    res,
    })
}

// POST /api/sd/applications/:id/review
func (h *SDHandler) ReviewApplication(c *fiber.Ctx) error {
    requestID, err := uuid.Parse(c.Params("id"))
    if err != nil {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "ID คำร้องไม่ถูกต้อง"})
    }

    userID, err := h.getUserID(c)
    if err != nil {
        return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": err.Error()})
    }

    var req requests.ReviewRequest
    if err := c.BodyParser(&req); err != nil {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "รูปแบบข้อมูลไม่ถูกต้อง"})
    }

    if err := h.useCase.ReviewApplication(c.UserContext(), userID, requestID, req); err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
    }

    return c.JSON(fiber.Map{"message": "ดำเนินการพิจารณาเรียบร้อยแล้ว"})
}

// PUT /api/sd/requests/:id/award-type
func (h *SDHandler) UpdateAwardType(c *fiber.Ctx) error {
    requestID, err := uuid.Parse(c.Params("id"))
    if err != nil {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "ID คำร้องไม่ถูกต้อง"})
    }

    userID, err := h.getUserID(c)
    if err != nil {
        return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": err.Error()})
    }

    var req requests.UpdateAwardTypeRequest
    if err := c.BodyParser(&req); err != nil {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "ข้อมูลไม่ถูกต้อง"})
    }

    if err := h.useCase.UpdateAwardType(c.UserContext(), userID, requestID, req); err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
    }

    return c.JSON(fiber.Map{"message": "แก้ไขประเภทรางวัลเรียบร้อยแล้ว"})
}

// GET /api/sd/awards
func (h *SDHandler) GetAvailableAwards(c *fiber.Ctx) error {
    userID, err := h.getUserID(c)
    if err != nil {
        return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": err.Error()})
    }

    res, err := h.useCase.GetAvailableAwards(c.UserContext(), userID)
    if err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
    }

    return c.JSON(fiber.Map{
        "message": "ดึงข้อมูลรางวัลสำหรับเลือกประเภทสำเร็จ",
        "data":    res,
    })
}

// GET /api/sd/awards
func (h *SDHandler) GetCampusAwardsByPeriod(c *fiber.Ctx) error {
    userID, err := h.getUserID(c)
    if err != nil {
        return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": err.Error()})
    }

    res, err := h.useCase.GetCampusAwardsByPeriod(c.UserContext(), userID)
    if err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
    }

    return c.JSON(fiber.Map{
        "message": "ดึงข้อมูลรายการรางวัลแยกตามช่วงเวลาสำเร็จ",
        "data":    res,
    })
}

// GET /api/sd/awards/:id
func (h *SDHandler) GetAwardByID(c *fiber.Ctx) error {
    awardID, err := uuid.Parse(c.Params("id"))
    if err != nil {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "ID รางวัลไม่ถูกต้อง"})
    }

    userID, err := h.getUserID(c)
    if err != nil {
        return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": err.Error()})
    }

    res, err := h.useCase.GetAwardDetail(c.UserContext(), userID, awardID)
    if err != nil {
        return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": err.Error()})
    }

    return c.JSON(fiber.Map{
        "message": "ดึงข้อมูลรายละเอียดรางวัลสำเร็จ",
        "data":    res,
    })
}

// GET /api/sd/periods/:id
func (h *SDHandler) GetPeriodByID(c *fiber.Ctx) error {
    id, err := uuid.Parse(c.Params("id"))
    if err != nil {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "รูปแบบ ID ไม่ถูกต้อง"})
    }

    userID, err := h.getUserID(c)
    if err != nil {
        return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": err.Error()})
    }

    res, err := h.useCase.GetPeriodDetail(c.UserContext(), userID, id)
    if err != nil {
        return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
    }

    return c.Status(fiber.StatusOK).JSON(fiber.Map{
        "message": "ดึงข้อมูลรอบการสมัครสำเร็จ",
        "data":    res,
    })
}

// GET /api/announcements/:id
func (h *SDHandler) GetAnnouncementByID(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "ID ของประกาศไม่ถูกต้อง"})
	}

	res, err := h.useCase.GetAnnouncementDetail(c.UserContext(), id)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{
		"message": "ดึงข้อมูลประกาศสำเร็จ",
		"data":    res,
	})
}

// GetRequestsForSD: GET /api/sd/all-requests
func (h *SDHandler) GetAllRequests(c *fiber.Ctx) error {
    userID, err := h.getUserID(c)
    if err != nil {
        return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
            "error": "ไม่พบข้อมูลผู้ใช้งานในระบบ",
        })
    }

    requests, err := h.useCase.GetRequestsForSD(c.UserContext(), userID)
    if err != nil {
        if err.Error() == "ไม่มีสิทธิ์เข้าถึงข้อมูลระดับ SD" {
            return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": err.Error()})
        }
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
    }

    return c.Status(fiber.StatusOK).JSON(fiber.Map{
        "message": "ดึงข้อมูลคำร้องทั้งหมดในวิทยาเขตเรียบร้อยแล้ว",
        "data":    requests,
    })
}