package main

import (
	"fmt"
	"log"

	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/configs"
	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/internal/wire"
	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/router"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

func main() {
	// Initialize handler and JWT service
	handler, err := wire.InitializeHandler()
	if err != nil {
        // ถ้า S3 หรือ DB ตั้งค่าผิดพลาด โปรแกรมจะหยุดทำงานตรงนี้พร้อมบอกสาเหตุ
        log.Fatalf("Failed to initialize system: %v", err)
    }

	// Initialize Fiber server
	cfg := configs.ProvideConfig()

	// Fiber app
	app := fiber.New()

	// Cors config
	app.Use(cors.New(cors.Config{
		AllowMethods: "GET,POST,PUT,DELETE,PATCH",
		AllowOrigins:  cfg.FrontendURL,
		AllowHeaders: "Origin, Content-Type, Accept, Authorization, Cookie, Set-Cookie",
		AllowCredentials: true,
		ExposeHeaders:    "Set-Cookie",
		MaxAge:           86400, // 24 hours
	}))

	router.RegisterApiRouter(app, handler, cfg)

	// Debug route to see all routes
	app.Get("/__routes", func(c *fiber.Ctx) error {
		return c.JSON(app.GetRoutes())
	})

	if err := app.Listen(fmt.Sprintf(":%s", cfg.Port)); err != nil {
		panic(err)
	}
}
