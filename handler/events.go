package handler

import (
	"daululoom-alamgir-server/database"
	"daululoom-alamgir-server/model"
	"daululoom-alamgir-server/utils"
	"errors"
	"fmt"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

// GetAllEvents query all events
func GetAllEvents(c *fiber.Ctx) error {
	db := database.DB
	var events []model.Event
	db.Find(&events)
	return c.JSON(fiber.Map{"status": "success", "message": "All events", "data": events})
}

// GetAllEventsPublic query all events
func GetAllEventsPublic(c *fiber.Ctx) error {
	db := database.DB
	var events []model.Event
	db.Find(&events)

	lang := c.Params("lang")
	var events_lang []model.EventLang
	if lang == "ur" {
		for _, event := range events {
			new_event := model.EventLang{
				ID:          event.ID,
				Title:       event.TitleUr,
				Date:        event.DateUr,
				EventOwner:  event.EventOwnerUr,
				Description: event.DescriptionUr,
				Address:     event.AddressUr,
				EventPic:    event.EventPic,
				CreatedAt:   event.CreatedAt,
				UpdatedAt:   event.UpdatedAt,
			}
			events_lang = append(events_lang, new_event)
		}
	} else {
		for _, event := range events {
			new_event := model.EventLang{
				ID:          event.ID,
				Title:       event.Title,
				Date:        event.Date,
				EventOwner:  event.EventOwner,
				Description: event.Description,
				Address:     event.Address,
				EventPic:    event.EventPic,
				CreatedAt:   event.CreatedAt,
				UpdatedAt:   event.UpdatedAt,
			}
			events_lang = append(events_lang, new_event)
		}
	}

	return c.JSON(fiber.Map{"status": "success", "message": "All events", "data": events_lang})
}

// GetEventDetailsPublic retrieves event details based on event ID and language
func GetEventDetailsPublic(c *fiber.Ctx) error {
	// Retrieve event ID and language from request parameters
	eventID := c.Params("id")
	lang := c.Params("lang")

	// Parse event ID to uint
	eventIDUint, err := strconv.ParseUint(eventID, 10, 64)
	if err != nil {
		// Handle error if event ID is not a valid integer
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Invalid event ID",
		})
	}

	// Retrieve event details from the database based on event ID
	var event model.Event
	db := database.DB
	if err := db.Where("id = ?", eventIDUint).First(&event).Error; err != nil {
		// Handle error if event with the specified ID is not found
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"status":  "error",
				"message": "Event not found",
			})
		}
		// Handle other database-related errors
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "error",
			"message": "Failed to retrieve event details",
		})
	}

	// Create an event language struct to store language-specific details
	var eventLang model.EventLang
	if lang == "ur" {
		eventLang = model.EventLang{
			ID:          event.ID,
			Title:       event.TitleUr,
			Date:        event.DateUr,
			EventOwner:  event.EventOwnerUr,
			Description: event.DescriptionUr,
			Address:     event.AddressUr,
			EventPic:    event.EventPic,
			CreatedAt:   event.CreatedAt,
			UpdatedAt:   event.UpdatedAt,
		}
	} else {
		eventLang = model.EventLang{
			ID:          event.ID,
			Title:       event.Title,
			Date:        event.Date,
			EventOwner:  event.EventOwner,
			Description: event.Description,
			Address:     event.Address,
			EventPic:    event.EventPic,
			CreatedAt:   event.CreatedAt,
			UpdatedAt:   event.UpdatedAt,
		}
	}

	// Return event details based on the specified language
	return c.JSON(fiber.Map{"status": "success", "message": "Event details", "data": eventLang})
}

// GetEvent query event
func GetEvent(c *fiber.Ctx) error {
	id := c.Params("id")
	db := database.DB
	var event model.Event
	db.Find(&event, id)
	if event.ID == 0 {
		return c.Status(404).JSON(fiber.Map{"status": "error", "message": "No event found with ID", "data": nil})

	}
	return c.JSON(fiber.Map{"status": "success", "message": "Event found", "data": event})
}

// CreateEvent new event
func CreateEvent(c *fiber.Ctx) error {
	// File upload
	filePath := ""
	file, fileErr := c.FormFile("event_pic")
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

	event := model.Event{
		Title:         c.FormValue("title"),
		Date:          c.FormValue("date"),
		EventOwner:    c.FormValue("event_owner"),
		Description:   c.FormValue("description"),
		Address:       c.FormValue("address"),
		TitleUr:       c.FormValue("title_ur"),
		DateUr:        c.FormValue("date_ur"),
		EventOwnerUr:  c.FormValue("event_owner_ur"),
		DescriptionUr: c.FormValue("description_ur"),
		AddressUr:     c.FormValue("address_ur"),
		EventPic:      filePath,
	}
	db := database.DB
	err := db.Create(&event).Error
	if err != nil {
		c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Problem creating event",
			"data":    err.Error(),
		})
	}
	return c.JSON(fiber.Map{"status": "success", "message": "Created event", "data": event})
}

// DeleteEvent delete event
func DeleteEvent(c *fiber.Ctx) error {
	id := c.Params("id")
	db := database.DB

	var event model.Event
	db.First(&event, id)
	if event.ID == 0 {
		return c.Status(404).JSON(fiber.Map{"status": "error", "message": "No event found with ID", "data": nil})

	}
	db.Delete(&event)
	return c.JSON(fiber.Map{"status": "success", "message": "Event successfully deleted", "data": nil})
}
