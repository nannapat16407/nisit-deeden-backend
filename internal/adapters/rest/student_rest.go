package rest

import (
	"strconv"

	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/domain/requests"
	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/domain/responses"
	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/domain/usecases"
	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/utils"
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

    awards, err := h.useCase.GetAvailableAwards(c.UserContext(), userID)
    if err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
    }

    response := utils.MapToAwardResponses(awards)
    return c.JSON(fiber.Map{
        "message": "Fetched available awards for your campus",
        "data":    response,
    })
}

// POST /api/student/apply
func (h *StudentHandler) CreateApplication(c *fiber.Ctx) error {
    userID, err := h.getUserID(c)
    if err != nil {
        return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": err.Error()})
    }

    campusID, _ := strconv.Atoi(c.FormValue("campus_id"))
    awardID, err := uuid.Parse(c.FormValue("award_id"))
    if err != nil {
        return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{"error": "invalid award_id format"})
    }

    form, err := c.MultipartForm()
    if err != nil {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "failed to parse multipart form"})
    }
    files := form.File["files"]

    req := requests.CreateApplicationRequest{
        CampusID: campusID,
        AwardID:  awardID,
        Files:    files,
    }

    if req.AwardID == uuid.Nil {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "award_id is required"})
    }
    if len(req.Files) == 0 {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "at least one file is required"})
    }

    result, err := h.useCase.SubmitApplication(c.UserContext(), userID, req)
    if err != nil {
        if err.Error() == "คุณได้ยื่นคำร้องสำหรับทุนนี้ไปแล้ว ไม่สามารถส่งซ้ำได้" {
            return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": err.Error()})
        }
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
    }
    response := utils.MapToSubmitResponse(result)

    return c.Status(fiber.StatusCreated).JSON(fiber.Map{
        "message": "Application submitted successfully",
        "data":    response,
    })
}

// GET /api/student/my-requests
func (h *StudentHandler) GetMyRequests(c *fiber.Ctx) error {
    userID, err := h.getUserID(c)
    if err != nil {
        return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": err.Error()})
    }

    results, err := h.useCase.GetMyApplications(c.UserContext(), userID)
    if err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
    }

    response := utils.MapToApplicationResponses(results)

    return c.Status(fiber.StatusOK).JSON(fiber.Map{
        "data": response,
    })
}

// GET /api/student/profile
func (h *StudentHandler) GetProfile(c *fiber.Ctx) error {
    userID, err := h.getUserID(c)
    if err != nil {
        return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Unauthorized"})
    }

    profile, err := h.useCase.GetStudentProfile(c.UserContext(), userID)
    if err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
    }

    return c.Status(fiber.StatusOK).JSON(fiber.Map{
        "message": "Successfully retrieved profile",
        "data":    profile,
    })
}

// GET /api/student/check-application?period_id=xxx
func (h *StudentHandler) IsAppliedInPeriod(c *fiber.Ctx) error {
    userID, err := h.getUserID(c)
    if err != nil {
        return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": err.Error()})
    }

    periodIDStr := c.Query("period_id")
    if periodIDStr == "" {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "ต้องระบุ period_id"})
    }

    periodID, err := uuid.Parse(periodIDStr)
    if err != nil {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "รูปแบบ period_id ไม่ถูกต้อง"})
    }

    applied, err := h.useCase.IsStudentAppliedInPeriod(c.UserContext(), userID, periodID)
    if err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
    }

    return c.JSON(responses.IsAppliedResponse{
        IsApplied: applied,
    })
}

// GET /api/student/current-awards
func (h *StudentHandler) GetCurrentPeriodAwards(c *fiber.Ctx) error {
    userID, err := h.getUserID(c)
    if err != nil {
        return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": err.Error()})
    }

    response, err := h.useCase.GetCurrentPeriodAwards(c.UserContext(), userID)
    if err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
    }

    return c.JSON(fiber.Map{
        "message": "Fetched current period awards for your campus",
        "data":    response,
    })
}