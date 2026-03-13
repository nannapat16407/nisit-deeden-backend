package router

import (
	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/configs"
	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/internal/adapters/rest"
	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/middlewares"
	"github.com/gofiber/fiber/v2"
)

func RegisterApiRouter(app *fiber.App, handler *rest.Handler, config *configs.Config) {
	encryptor := middlewares.NewCookieEncryptor(config.JWTSecret)

	api := app.Group("/api")

	// ============================================
	// 🔓 PUBLIC ROUTES
	// ============================================
	
	api.Get("/", func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"status":  "OK",
			"message": "API is running",
			"code": "K78L",
			"success": true,
		})
	})

	// Public University Structure Route
	api.Get("/university-structure", handler.University.GetStructure)

	// OAuth Authentication Routes
	auth := api.Group("/auth")
	auth.Get("/google", handler.Auth.Login)
	auth.Get("/google/callback", handler.Auth.Callback)
	auth.Get("/session", handler.Auth.SetSession)
	auth.Post("/logout", handler.Auth.Logout)
	auth.Get("/logout", handler.Auth.Logout)
	auth.Get("/me", middlewares.OptionalAuthMiddleware(config.JWTSecret, encryptor), handler.Auth.GetUserInfo)
	auth.Post("/register", handler.Auth.Register)

	// ============================================
	// 🔒 PROTECTED ROUTES
	// ============================================

	// Required Auth
	protected := api.Group("")
	protected.Use(middlewares.RequiredAuthMiddleware(config.JWTSecret, encryptor))

	// All User Routes
	protected.Get("/request/:id/detail", handler.Request.GetRequestDetail)
	protected.Get("/users/profile", handler.User.GetUserProfile)
	protected.Get("/history-success", handler.Request.GetSuccessHistory)
	
	// Student Routes
	student := protected.Group("/student")
	{
		student.Get("/awards", handler.Student.GetAwards)
		student.Post("/apply", handler.Student.CreateApplication)
		student.Get("/my-requests", handler.Student.GetMyRequests)
		student.Get("/my-requests/:id", handler.Request.GetRequestHistory)
		student.Get("/profile", handler.Student.GetProfile)
		student.Get("/check-application", handler.Student.IsAppliedInPeriod)
		student.Get("/current-period", handler.Student.GetCurrentPeriodAwards)
		student.Get("/requests/:reqID/award-template", handler.Request.GetAwardTemplateByRequest)
		student.Patch("/requests/:id/resubmit", handler.Student.ResubmitDocuments)
	}

	// SD Routes
	sd := protected.Group("/sd")
	{
		// period routes
		sd.Post("/periods", handler.SD.CreatePeriod)
		sd.Get("/periods", handler.SD.GetAllPeriods)
		sd.Put("/periods/:id", handler.SD.UpdatePeriod)
		sd.Delete("/periods/:id", handler.SD.DeletePeriod)
		sd.Get("/periods/:id", handler.SD.GetPeriodByID)
		// award routes
		sd.Post("/awards", handler.SD.CreateAward)
		sd.Patch("/awards/:id", handler.SD.UpdateAward)
		sd.Delete("/awards/:id", handler.SD.DeleteAward)
		sd.Get("/awards", handler.SD.GetCampusAwardsByPeriod)
		sd.Get("/awards-type", handler.SD.GetAvailableAwards)
		sd.Get("/awards/:id", handler.SD.GetAwardByID)
		// announcement routes
		sd.Post("/announcements", handler.SD.CreateAnnouncement)
		sd.Put("/announcements/:id", handler.SD.UpdateAnnouncement)
		sd.Delete("/announcements/:id", handler.SD.DeleteAnnouncement)
		sd.Get("/announcements", handler.SD.GetPublicAnnouncements)
		sd.Get("/announcements/:id", handler.SD.GetAnnouncementByID)
		// Requests routes
		sd.Get("/requests", handler.SD.GetPendingApplications)
		sd.Patch("/requests/:id/review", handler.SD.ReviewApplication)
		sd.Put("/requests/:id/award-type", handler.SD.UpdateAwardType)
		sd.Get("/all-requests", handler.SD.GetAllRequests)
	}	

	// Department Head Routes
	deptHead := protected.Group("/department-head")
	{
		deptHead.Get("/requests", handler.DepartmentHead.GetRequests)
		deptHead.Patch("/requests/:id/review", handler.Request.Review)
	}

	// Admin Routes
	admin := protected.Group("/admin")
	{
		// User Management Routes
		admin.Post("/users", handler.Admin.CreateUser)
		admin.Get("/users", handler.Admin.GetAllUsers)
		admin.Get("/users/:userID", handler.Admin.GetUserByID)
		admin.Patch("/users/:userID", handler.Admin.UpdateUser)
		admin.Delete("/users/:userID", handler.Admin.DeleteUser)
		// Campus Routes
		admin.Post("/campus", handler.Admin.CreateCampus)
		admin.Get("/campus", handler.Admin.GetAllCampuses)
		admin.Get("/campus/:id", handler.Admin.GetCampusByID)
		admin.Patch("/campus/:id", handler.Admin.PatchCampus)
		// Faculty Routes
		admin.Post("/faculty", handler.Admin.CreateFaculty)
		admin.Get("/campus/:campusID/faculties", handler.Admin.GetAllFacultiesByCampusID)
		admin.Get("/campus/:campusID/faculties/:facultyID", handler.Admin.GetFacultyByID)
		admin.Patch("/campus/:campusID/faculties/:facultyID", handler.Admin.PatchFaculty)
		// Department Routes
		admin.Post("/campus/:campusID/faculty/:facultyID/department", handler.Admin.CreateDepartment)
		admin.Get("/faculty/:facultyID/departments", handler.Admin.GetAllDepartmentsByFaculty)
		admin.Get("/faculty/:facultyID/departments/:deptID", handler.Admin.GetDepartmentByID)
		admin.Patch("/faculty/:facultyID/departments/:deptID", handler.Admin.PatchDepartment)
		// Role Routes
		admin.Post("/role", handler.Admin.CreateRole)
		admin.Get("/role/:refType/:refID/:roleID", handler.Admin.GetRoleByID)
		admin.Get("/roles", handler.Admin.GetAllRoles)
		admin.Patch("/role/:refType/:refID/:roleID", handler.Admin.UpdateRole)
		admin.Delete("/role/:refType/:refID/:roleID", handler.Admin.DeleteRole)
	}

	// Vice Dean Routes
	viceDean := protected.Group("/vice-dean")
	{
		viceDean.Get("/requests", handler.Request.GetViceDeanRequests)
		viceDean.Patch("/requests/:id/review", handler.Request.Review)
	}

	// Dean Routes
	dean := protected.Group("/dean")
	{
		dean.Get("/requests", handler.Request.GetDeanRequests)
		dean.Patch("/requests/:id/review", handler.Request.DeanReview)
	}

	// Committee Routes
	committee := protected.Group("/committee")
	{
		committee.Get("/requests", handler.Committee.GetPendingRequests)
		committee.Post("/applications/bulk-review", handler.Committee.BulkReview)
		committee.Post("/upload/period/:id", handler.Upload.UploadCommitteeFile)
	}

	// President Routes
	president := protected.Group("/president")
	{
		president.Get("/requests", handler.President.GetPendingRequests)
		president.Post("/upload/period/:id", handler.Upload.UploadPresidentFile)
	}
}