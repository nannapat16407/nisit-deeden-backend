package router

import (
	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/configs"
    "github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/internal/adapters/rest"
	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/middlewares"    
	"github.com/gofiber/fiber/v2"
)

func RegisterApiRouter(app *fiber.App, handler *rest.Handler, config *configs.Config) {
	// Create cookie encryptor for middleware
	encryptor := middlewares.NewCookieEncryptor(config.JWTSecret)

	api := app.Group("/api")
	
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
	// Health check
	api.Get("/", func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"status":  "OK",
			"message": "API is running",
		})
	})

	// All User
	api.Get("/awards", handler.Student.GetAwards)

	// SD
	sd := api.Group("/sd")
	{
		sd.Post("/periods", handler.SD.AdminCreatePeriod)
		sd.Get("/periods", handler.SD.AdminGetAllPeriods)
		sd.Post("/awards", handler.SD.AdminCreateAward)
		sd.Put("/periods/:id", handler.SD.AdminUpdatePeriod)
		sd.Delete("/periods/:id", handler.SD.AdminDeletePeriod)
		sd.Put("/awards/:id", handler.SD.AdminUpdateAward)
		sd.Delete("/awards/:id", handler.SD.AdminDeleteAward)
	}
	
	// Student
	student := api.Group("/student")
	{
		
		student.Post("/apply", handler.Student.CreateApplication)
		student.Get("/my-requests", handler.Student.GetMyRequests)
	}

	// Department Head
	deptHead := api.Group("/department-head")
	{
		deptHead.Get("/requests", handler.DepartmentHead.GetRequests)
	}

	// ============================================
	// OAuth Authentication Routes
	// ============================================
	auth := api.Group("/auth")

	// Google OAuth login - initiates OAuth flow
	auth.Get("/google", handler.Auth.Login)

	// Google OAuth callback - handles OAuth redirect
	auth.Get("/google/callback", handler.Auth.Callback)

	// Logout - clears auth cookie
	auth.Post("/logout", handler.Auth.Logout)
	auth.Get("/logout", handler.Auth.Logout) // Support both POST and GET

	// Get current user info - uses OptionalAuthMiddleware (no auth required)
	auth.Get("/me", middlewares.OptionalAuthMiddleware(config.JWTSecret, encryptor), handler.Auth.GetUserInfo)

	// ============================================
	// Protected User Routes (requires authentication)
	// ============================================
	users := api.Group("/users")
	users.Use(middlewares.RequiredAuthMiddleware(config.JWTSecret, encryptor))

	// User routes will be added here
	// users.Get("/profile", handler.User.GetProfile)
	// users.Put("/profile", handler.User.UpdateProfile)
}
