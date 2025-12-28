package main

import (
	"fmt"

	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/configs"
	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/internal/wire"
	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/router"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

func main() {
	// Initialize handler and JWT service
	handler := wire.InitializeHandler()

	// Initialize Fiber server
	cfg := configs.ProvideConfig()

	// Fiber app
	app := fiber.New()

	// Cors config
	app.Use(cors.New(cors.Config{
		AllowMethods: "GET,POST,PUT,DELETE,PATCH",
		AllowOrigins: "*",
	}))

	router.RegisterApiRouter(app, handler)

	// Debug route to see all routes
	app.Get("/__routes", func(c *fiber.Ctx) error {
		return c.JSON(app.GetRoutes())
	})

	if err := app.Listen(fmt.Sprintf(":%s", cfg.Port)); err != nil {
		panic(err)
	}
}
