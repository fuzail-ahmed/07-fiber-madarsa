package handler

import (
	"daululoom-alamgir-server/database"
	"daululoom-alamgir-server/model"

	"github.com/gofiber/fiber/v2"
)

// CreateMigration creates a new migration entry.
func CreateMigration(c *fiber.Ctx) error {
	// 1. Parse request body
	type NewMigration struct {
		Version string `json:"version"`
	}

	var newMigration NewMigration
	if err := c.BodyParser(&newMigration); err != nil {
		return c.Status(400).JSON(fiber.Map{"status": "error", "message": "Invalid request body", "data": err.Error()})
	}

	// 2. Check for uniqueness constraint violation on Version
	if err := migrationVersionExists(c, newMigration.Version); err != nil {
		return err
	}

	// 3. Create the migration entry
	migration := model.Migration{
		Version: newMigration.Version,
	}
	if err := database.DB.Create(&migration).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"status": "error", "message": "Error creating migration", "data": err.Error()})
	}

	// 4. Respond with success message and migration data
	return c.JSON(fiber.Map{"status": "success", "message": "Migration created successfully", "data": migration})
}

// migrationVersionExists checks if a migration version already exists.
func migrationVersionExists(c *fiber.Ctx, version string) error {
	var count int64
	if err := database.DB.Model(&model.Migration{}).Where("version = ?", version).Count(&count).Error; err != nil {
		return err
	}

	if count > 0 {
		return c.Status(400).JSON(fiber.Map{"status": "error", "message": "Migration version already exists", "data": nil})
	}

	return nil
}

// GetMigrationCount retrieves the total number of migrations in the table.
func GetMigrationCount(c *fiber.Ctx) error {
	var count int64
	if err := database.DB.Model(&model.Migration{}).Count(&count).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"status": "error", "message": "Error fetching migration count", "data": err.Error()})
	}

	// Respond with migration count
	return c.JSON(fiber.Map{"status": "success", "message": "Migration count retrieved", "data": count})
}
