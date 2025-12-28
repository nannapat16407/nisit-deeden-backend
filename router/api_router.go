package router

import (
	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/internal/adapters/rest"

	"github.com/gofiber/fiber/v2"
)

func RegisterApiRouter(app *fiber.App, handler *rest.Handler) {
	api := app.Group("/")

	// Health check
	api.Get("/", func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"success": true,
		})
	})
}