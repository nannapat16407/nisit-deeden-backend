package rest

import (
	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/domain/requests"
	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/domain/usecases"
	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/utils"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type RequestHandler struct {
    useCase *usecases.RequestUseCase
}

func ProvideRequestHandler(useCase *usecases.RequestUseCase) *RequestHandler {
	return &RequestHandler{useCase: useCase}
}

func (h *RequestHandler) Review(c *fiber.Ctx) error {
    requestID, _ := uuid.Parse(c.Params("id"))
    userID, err := h.getUserID(c)
    if err != nil {
        return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": err.Error()})
    }

    var dto requests.ReviewRequest
    if err := c.BodyParser(&dto); err != nil {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid body"})
    }

    if err := h.useCase.ReviewRequest(c.Context(), userID, requestID, dto); err != nil {
        return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": err.Error()})
    }

    return c.JSON(fiber.Map{"message": "พิจารณาคำร้องเรียบร้อยแล้ว"})
}

// POST /api/requests/:id/dean-review
func (h *RequestHandler) DeanReview(c *fiber.Ctx) error {
	requestID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "รูปแบบ Request ID ไม่ถูกต้อง",
		})
	}

	userID, err := h.getUserID(c)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "ไม่พบสิทธิ์การเข้าใช้งาน",
		})
	}

	action := c.FormValue("action")
	comment := c.FormValue("comment")
	file, _ := c.FormFile("ใบสมัครที่ลงนามโดยคณบดี")

	dto := requests.DeanReviewRequest{
		Action:  requests.ReviewAction(action),
		Comment: comment,
		File:    file,
	}

	if err := h.useCase.DeanReviewRequest(c.UserContext(), userID, requestID, dto); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "คณบดีพิจารณาคำร้องและลงนามเอกสารเรียบร้อยแล้ว",
	})
}

func (h *RequestHandler) getUserID(c *fiber.Ctx) (uuid.UUID, error) {
    val := c.Locals("user_id")
    if val == nil { return uuid.Nil, fiber.NewError(fiber.StatusUnauthorized, "User context not found") }
    
    idStr, ok := val.(string)
    if !ok { return uuid.Nil, fiber.NewError(fiber.StatusInternalServerError, "Invalid context type") }
    
    return uuid.Parse(idStr)
}

// GET /api/vice-dean/requests
func (h *RequestHandler) GetViceDeanRequests(c *fiber.Ctx) error {
    userID, err := h.getUserID(c)
    if err != nil {
        return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": err.Error()})
    }

    requests, err := h.useCase.GetRequestsForViceDean(c.Context(), userID)
    if err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
    }

    return c.JSON(fiber.Map{"data": requests})
}

// GET /api/dean/requests
func (h *RequestHandler) GetDeanRequests(c *fiber.Ctx) error {
    userID, err := h.getUserID(c)
    if err != nil {
        return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": err.Error()})
    }

    requests, err := h.useCase.GetRequestsForDean(c.Context(), userID)
    if err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
    }

    return c.JSON(fiber.Map{"data": requests})
}

// GET /api/student/my-requests/:id
func (h *RequestHandler) GetRequestHistory(c *fiber.Ctx) error {
    id, _ := uuid.Parse(c.Params("id"))
    userID, _ := h.getUserID(c)

    request, err := h.useCase.GetRequestDetails(c.UserContext(), id, userID)
    if err != nil {
        return c.Status(404).JSON(fiber.Map{"error": err.Error()})
    }

    return c.JSON(fiber.Map{
        "message": "ดึงข้อมูลประวัติคำร้องสำเร็จ",
        "data":    utils.MapToRequestDetailResponse(request),
    })
}

// GET /api/requests/:id
func (h *RequestHandler) GetRequestDetail(c *fiber.Ctx) error {
    reqID, err := uuid.Parse(c.Params("id"))
    if err != nil {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "รูปแบบ Request ID ไม่ถูกต้อง"})
    }

    detail, err := h.useCase.GetRequestDetail(c.UserContext(), reqID)
    if err != nil {
        return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
    }
    
    return c.JSON(fiber.Map{"data": detail})
}

// GetAwardTemplateByRequest: GET /api/requests/:reqID/award-template
func (h *RequestHandler) GetAwardTemplateByRequest(c *fiber.Ctx) error {
	// รับ Request ID จาก URL
	reqID, err := uuid.Parse(c.Params("reqID"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "รูปแบบ Request ID ไม่ถูกต้อง"})
	}

	res, err := h.useCase.GetAwardTemplateByRequestID(c.UserContext(), reqID)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(res)
}

// GetSuccessHistory: GET /api/history-success
func (h *RequestHandler) GetSuccessHistory(c *fiber.Ctx) error {
    periods, err := h.useCase.GetSuccessHistory(c.UserContext())
    if err != nil {
        return c.Status(500).JSON(fiber.Map{"error": err.Error()})
    }
    return c.JSON(fiber.Map{"data": periods})
}