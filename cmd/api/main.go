package main

import (
	"log"
	"os"

	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/internal/wire"
	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/router"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

func main() {
	// Initialize handler via Wire DI
	handler := wire.InitializeHandler()


	// Initialize Fiber server
	app := fiber.New(fiber.Config{
		Prefork:       false,
		CaseSensitive: false,
	})

	// CORS middleware
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowMethods: "GET,POST,PATCH,PUT,DELETE,OPTIONS",
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
	}))
	// Register API routes
	router.RegisterApiRouter(app, handler)

	// Determine port
	port := os.Getenv("PORT")
	if port == "" {
		port = "8000"
	}

	// Start server
	log.Printf("🚀 Server listening on :%s", port)
	if err := app.Listen(":" + port); err != nil {
		log.Fatal(err)
	}
}
