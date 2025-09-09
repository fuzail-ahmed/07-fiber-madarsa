package handler

import (
	"daululoom-alamgir-server/database"
	"daululoom-alamgir-server/model"
	"daululoom-alamgir-server/utils"
	"fmt"

	"github.com/gofiber/fiber/v2"
)

// GetAllEventImage query all event_images
func GetAllEventImage(c *fiber.Ctx) error {
	db := database.DB
	var event_images []model.EventImage
	db.Find(&event_images)
	return c.JSON(fiber.Map{"status": "success", "message": "All event images", "data": event_images})
}

// GetEventImage query event_image
func GetEventImage(c *fiber.Ctx) error {
	id := c.Params("id")
	db := database.DB
	var event_image model.EventImage
	db.Find(&event_image, id)
	if event_image.ID == 0 {
		return c.Status(404).JSON(fiber.Map{"status": "error", "message": "No event image found with ID", "data": nil})

	}
	return c.JSON(fiber.Map{"status": "success", "message": "Event image found", "data": event_image})
}

// CreateEventImage new event_image
func CreateEventImage(c *fiber.Ctx) error {
	// TODO: Validation

	// File upload
	filePath := ""
	file, fileErr := c.FormFile("img")
	if fileErr != nil {
		if fileErr.Error() != utils.ErrFiberFileMissing {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"status":  "error",
				"message": "Couldn't upload img",
				"data":    fileErr.Error(),
			})
		}
	}

	if fileErr == nil {
		saveFileErr := c.SaveFile(file, fmt.Sprintf("uploads/event-image/%s", file.Filename))
		if saveFileErr != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"status":  "error",
				"message": "Couldn't upload img",
				"data":    saveFileErr,
			})
		}
		filePath = fmt.Sprintf("uploads/event-image/%s", file.Filename)
	}
	// End: File Upload

	event_image := model.EventImage{
		Img:      filePath,
		ImgAlt:   c.FormValue("img_alt"),
		ImgAltUr: c.FormValue("img_alt_ur"),
		EventID:  c.FormValue("event_id"),
	}
	db := database.DB
	db.Create(&event_image)
	return c.JSON(fiber.Map{"status": "success", "message": "Created event image", "data": event_image})
}

// DeleteEventImage delete event_image
func DeleteEventImage(c *fiber.Ctx) error {
	id := c.Params("id")
	db := database.DB

	var event_image model.EventImage
	db.First(&event_image, id)
	if event_image.ID == 0 {
		return c.Status(404).JSON(fiber.Map{"status": "error", "message": "No event image found with ID", "data": nil})

	}
	db.Delete(&event_image)
	return c.JSON(fiber.Map{"status": "success", "message": "Event image successfully deleted", "data": nil})
}
