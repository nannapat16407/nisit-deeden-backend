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

    admin := api.Group("/admin")
    {
        admin.Post("/users", handler.User.AdminCreateUser)      // Create
        admin.Get("/users", handler.User.AdminGetAllUsers)      // Read All
        admin.Get("/users/:id", handler.User.AdminGetUser)      // Read One
        admin.Put("/users/:id", handler.User.AdminUpdateUser)   // Update
        admin.Delete("/users/:id", handler.User.AdminDeleteUser)// Delete
    }
}