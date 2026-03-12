package rest

import (
	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/domain/usecases"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type UploadHandler struct {
	useCase *usecases.UploadUseCase
}

func ProvideUploadHandler(useCase *usecases.UploadUseCase) *UploadHandler {
	return &UploadHandler{useCase: useCase}
}

// POST /api/upload/period/:id
func (h *UploadHandler) UploadCommitteeFile(c *fiber.Ctx) error {
    return h.handleFileUpload(c, "committee")
}

// POST /api/upload/period/:id
func (h *UploadHandler) UploadPresidentFile(c *fiber.Ctx) error {
    return h.handleFileUpload(c, "president")
}

func (h *UploadHandler) handleFileUpload(c *fiber.Ctx, fileType string) error {
    periodID, _ := uuid.Parse(c.Params("id"))
    
    file, err := c.FormFile("file")
    if err != nil {
        return c.Status(400).JSON(fiber.Map{"error": "ไม่พบไฟล์ที่ต้องการอัปโหลด"})
    }

    url, err := h.useCase.UploadPeriodFile(c.UserContext(), periodID, file, fileType)
    if err != nil {
        return c.Status(500).JSON(fiber.Map{"error": err.Error()})
    }

    return c.JSON(fiber.Map{
        "message": "อัปโหลดไฟล์สำเร็จ",
        "url":     url,
    })
}