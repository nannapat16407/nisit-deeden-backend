package rest

import (
	"errors"

	"github.com/nannapat16407/nisit-deeden-backend/domain/usecases"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type UploadHandler struct {
	useCase *usecases.UploadUseCase
}

func ProvideUploadHandler(useCase *usecases.UploadUseCase) *UploadHandler {
	return &UploadHandler{useCase: useCase}
}

// POST /api/committee/upload/period/:id
func (h *UploadHandler) UploadCommitteeFile(c *fiber.Ctx) error {
    return h.handleFileUpload(c, "committee")
}

// POST /api/president/upload/period/:id
func (h *UploadHandler) UploadPresidentFile(c *fiber.Ctx) error {
    return h.handleFileUpload(c, "president")
}

func (h *UploadHandler) getUserID(c *fiber.Ctx) (uuid.UUID, error) {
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

func (h *UploadHandler) handleFileUpload(c *fiber.Ctx, fileType string) error {
    periodID, _ := uuid.Parse(c.Params("id"))

    file, err := c.FormFile("file")
    if err != nil {
        return c.Status(400).JSON(fiber.Map{"error": "ไม่พบไฟล์ที่ต้องการอัปโหลด"})
    }

    userID, err := h.getUserID(c)
    if err != nil {
        return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": err.Error()})
    }

    url, err := h.useCase.UploadPeriodFile(c.UserContext(), periodID, file, fileType, userID)
    if err != nil {
        return c.Status(500).JSON(fiber.Map{"error": err.Error()})
    }

    return c.JSON(fiber.Map{
        "message": "อัปโหลดไฟล์สำเร็จ",
        "url":     url,
    })
}
