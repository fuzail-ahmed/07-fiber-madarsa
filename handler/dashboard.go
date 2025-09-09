package handler

import (
	"daululoom-alamgir-server/database"
	"daululoom-alamgir-server/model"

	"github.com/gofiber/fiber/v2"
)

// DashboardData represents the data to be returned by the dashboard endpoint
type DashboardData struct {
	FacultyCount           int64 `json:"faculty_count"`
	EventCount             int64 `json:"event_count"`
	GalleryCount           int64 `json:"gallery_count"`
	TestimonialsCount      int64 `json:"testimonials_count"`
	PersonnelCount         int64 `json:"personnel_count"`
	PaymentScreenshotCount int64 `json:"payment_screenshot_count"`
}

// DashboardHandler is the handler function for the dashboard endpoint
func DashboardHandler(c *fiber.Ctx) error {
	var data DashboardData

	// Fetch counts for each entity
	if err := database.DB.Model(&model.FacultyMember{}).Count(&data.FacultyCount).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"status": "error", "message": "Error fetching faculty count", "data": nil})
	}

	if err := database.DB.Model(&model.Event{}).Count(&data.EventCount).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"status": "error", "message": "Error fetching event count", "data": nil})
	}

	if err := database.DB.Model(&model.GalleryHeading{}).Count(&data.GalleryCount).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"status": "error", "message": "Error fetching gallery count", "data": nil})
	}

	if err := database.DB.Model(&model.Testimonials{}).Count(&data.TestimonialsCount).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"status": "error", "message": "Error fetching testimonials count", "data": nil})
	}

	if err := database.DB.Model(&model.Personnel{}).Count(&data.PersonnelCount).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"status": "error", "message": "Error fetching personnel count", "data": nil})
	}

	if err := database.DB.Model(&model.UserPaymentReceipt{}).Count(&data.PaymentScreenshotCount).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"status": "error", "message": "Error fetching payment screenshot count", "data": nil})
	}

	// Return the dashboard data
	return c.JSON(fiber.Map{"status": "success", "data": data})
}
