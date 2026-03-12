package main

import (
	"log"

	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/configs"
	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/internal/wire"
	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/router"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

func main() {
	// Load configuration
	config := configs.ProvideConfig()

	// Initialize handler via Wire DI
	handler, err := wire.InitializeHandler()
	if err != nil {
        log.Fatalf("Failed to initialize system: %v", err)
    }

	// Initialize Fiber server
	app := fiber.New(fiber.Config{
		Prefork:       false,
		CaseSensitive: false,
	})

	corsOrigins := config.AllowedOrigins
	if corsOrigins == "" {
		corsOrigins = config.FrontendURL
	}
	app.Use(cors.New(cors.Config{
		AllowOrigins:     corsOrigins,
		AllowMethods:     "GET,POST,PATCH,PUT,DELETE,OPTIONS",
		AllowHeaders:     "Origin, Content-Type, Accept, Authorization, Cookie, Set-Cookie, ngrok-skip-browser-warning",
		AllowCredentials: true,
		ExposeHeaders:    "Set-Cookie",
		MaxAge:           86400,
	}))

	// Register API routes
	router.RegisterApiRouter(app, handler, config)

	// Determine port
	port := config.Port
	if port == "" {
		port = "8008"
	}

	// Start server
	log.Printf("🚀 Server listening on :%s", port)
	if err := app.Listen(":" + port); err != nil {
		log.Fatal(err)
	}
}
