package router

import (
	"daululoom-alamgir-server/handler"
	"daululoom-alamgir-server/middleware"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
)

// SetupRoutes setup router api
func SetupRoutes(app *fiber.App) {
	// Middleware
	api := app.Group("/api", logger.New())
	api.Get("/", handler.Hello)

	// Auth
	auth := api.Group("/auth")
	auth.Post("/login", handler.Login)
	auth.Post("/forgot-password", handler.ForgotPassword)
	auth.Post("/reset-password", handler.ResetPassword)
	auth.Get("/logout", middleware.Protected(), handler.Logout)
	auth.Get("/validate", middleware.Protected(), handler.Validate)
	auth.Get("/profile", middleware.Protected(), handler.GetUserProfile)
	auth.Post("/save-settings", middleware.Protected(), handler.UpdatePassword)

	// Role
	role := api.Group("/role")
	role.Get("/", middleware.Protected(), handler.GetAllRoles)
	role.Get("/:id", middleware.Protected(), handler.GetRole)
	role.Post("/", handler.CreateRole)
	role.Patch("/:id", middleware.Protected(), handler.UpdateRole)
	role.Delete("/:id", middleware.Protected(), handler.DeleteRole)
	role.Post("/add-permissions", middleware.Protected(), handler.SaveRolePermissions)

	// permissions
	permission := api.Group("/permission")
	permission.Get("/", middleware.Protected(), handler.GetAllPermissions)
	permission.Get("/:id", middleware.Protected(), handler.GetPermission)
	permission.Post("/", middleware.Protected(), handler.CreatePermission)
	permission.Patch("/:id", middleware.Protected(), handler.UpdatePermission)
	permission.Delete("/:id", middleware.Protected(), handler.DeletePermission)

	// User
	user := api.Group("/user")
	user.Get("/", middleware.Protected(), handler.GetAllUsers)
	user.Get("/:id", middleware.Protected(), handler.GetUser)
	user.Post("/", handler.CreateUser)
	user.Patch("/:id", middleware.Protected(), handler.UpdateUser)
	user.Delete("/:id", middleware.Protected(), handler.DeleteUser)

	// EventImage
	event_image := api.Group("/event-image")
	event_image.Get("/", middleware.Protected(), handler.GetAllEventImage)
	event_image.Get("/:id", middleware.Protected(), handler.GetEventImage)
	event_image.Post("/", middleware.Protected(), handler.CreateEventImage)
	event_image.Delete("/:id", middleware.Protected(), handler.DeleteEventImage)

	// Events
	event := api.Group("/event")
	event.Get("/", middleware.Protected(), handler.GetAllEvents)
	event.Get("/:id", middleware.Protected(), handler.GetEvent)
	event.Post("/", middleware.Protected(), handler.CreateEvent)
	event.Delete("/:id", middleware.Protected(), handler.DeleteEvent)

	// FacultyMember
	faculty_member := api.Group("/faculty-member")
	faculty_member.Get("/", middleware.Protected(), handler.GetAllFacultyMember)
	faculty_member.Get("/:id", middleware.Protected(), handler.GetFacultyMember)
	faculty_member.Post("/", middleware.Protected(), handler.CreateFacultyMember)
	faculty_member.Delete("/:id", middleware.Protected(), handler.DeleteFacultyMember)

	// GalleryHeading
	gallery_heading := api.Group("/gallery-heading")
	gallery_heading.Get("/", middleware.Protected(), handler.GetAllGalleryHeadings)
	gallery_heading.Get("/:id", middleware.Protected(), handler.GetGalleryHeading)
	gallery_heading.Post("/", middleware.Protected(), handler.CreateGalleryHeading)
	gallery_heading.Delete("/:id", middleware.Protected(), handler.DeleteGalleryHeading)

	// GalleryImage
	gallery_image := api.Group("/gallery-image")
	gallery_image.Get("/", middleware.Protected(), handler.GetAllTestimonials)
	gallery_image.Get("/:id", middleware.Protected(), handler.GetGalleryImage)
	gallery_image.Post("/", middleware.Protected(), handler.CreateGalleryImage)
	gallery_image.Delete("/:id", middleware.Protected(), handler.DeleteGalleryImage)

	// Testimonials
	testimonials := api.Group("/testimonials")
	testimonials.Get("/", middleware.Protected(), handler.GetAllTestimonials)
	testimonials.Get("/:id", middleware.Protected(), handler.GetTestimonials)
	testimonials.Post("/", middleware.Protected(), handler.CreateTestimonials)
	testimonials.Delete("/:id", middleware.Protected(), handler.DeleteTestimonials)

	// Personnels
	personnels := api.Group("/personnels")
	personnels.Get("/", middleware.Protected(), handler.GetAllPersonnel)
	personnels.Get("/:id", middleware.Protected(), handler.GetPersonnel)
	personnels.Post("/", middleware.Protected(), handler.CreatePersonnel)
	personnels.Put("/:id", middleware.Protected(), handler.UpdatePersonnel)
	personnels.Delete("/:id", middleware.Protected(), handler.DeletePersonnel)

	// Personnels
	dashboard := api.Group("/dashboard")
	dashboard.Get("/", middleware.Protected(), handler.DashboardHandler)

	// Screenshots
	paymentReceipts := api.Group("/payment-receipts")
	paymentReceipts.Get("/", middleware.Protected(), handler.GetAllUserPaymentReceipts)

	// Public APIs
	publicAPIs := api.Group("/public")
	publicAPIs.Get("/faculty-members/:lang", handler.GetAllFacultyMembersPublic)
	publicAPIs.Get("/testimonials/:lang", handler.GetAllTestimonialsPublic)
	publicAPIs.Get("/events/:lang", handler.GetAllEventsPublic)
	publicAPIs.Get("/events/:id/:lang", handler.GetEventDetailsPublic)
	publicAPIs.Get("/gallery/:lang", handler.GetAllGalleryPublic)
	publicAPIs.Get("/personnel/:lang", handler.GetAllPersonnel)
	publicAPIs.Post("/register-screenshot", handler.CreateUserPaymentReceipt)
}
