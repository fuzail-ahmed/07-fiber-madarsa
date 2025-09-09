package handler

import (
	"daululoom-alamgir-server/database"
	"daululoom-alamgir-server/model"
	"errors"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

// CreatePermission creates a new permission.
func CreatePermission(c *fiber.Ctx) error {
	// 1. Parse request body
	type NewPermission struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}

	var newPermission NewPermission
	if err := c.BodyParser(&newPermission); err != nil {
		return c.Status(400).JSON(fiber.Map{"status": "error", "message": "Invalid request body", "data": err.Error()})
	}

	// 2. Create the permission in the database
	permission := model.Permission{
		Name:        newPermission.Name,
		Description: newPermission.Description,
	}

	// Handle potential uniqueness constraint violation on Name update
	if err := database.DB.Model(&permission).Where("name = ?", newPermission.Name).First(&model.Permission{}).Error; err == nil {
		return c.Status(400).JSON(fiber.Map{"status": "error", "message": "Permission name already exists", "data": nil})
	}

	// 2. Check for permission name existence (reused logic)
	if err := permissionNameExists(c, newPermission.Name); err != nil {
		return err
	}

	if err := database.DB.Create(&permission).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"status": "error", "message": "Error creating permission", "data": err.Error()})
	}

	// 3. Respond with success message and permission data
	return c.JSON(fiber.Map{"status": "success", "message": "Permission created successfully", "data": permission})
}

// permissionNameExists checks if a permission name already exists in the database.
func permissionNameExists(c *fiber.Ctx, name string) error {
	var count int64
	if err := database.DB.Model(&model.Permission{}).Where("name = ?", name).Count(&count).Error; err != nil {
		return err
	}

	if count > 0 {
		return c.Status(400).JSON(fiber.Map{"status": "error", "message": "Permission name already exists", "data": nil})
	}

	return nil
}

// GetAllPermissions retrieves all permissions.
func GetAllPermissions(c *fiber.Ctx) error {
	var permissions []model.Permission
	if result := database.DB.Find(&permissions); result.Error != nil {
		return c.Status(500).JSON(fiber.Map{"status": "error", "message": "Error fetching permissions", "data": result.Error.Error()})
	}

	// Respond with list of permissions
	return c.JSON(fiber.Map{"status": "success", "message": "Permissions retrieved", "data": permissions})
}

// GetPermission retrieves a permission by ID.
func GetPermission(c *fiber.Ctx) error {
	idStr := c.Params("id")

	// Convert ID to integer and check for valid format
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"status": "error", "message": "Invalid permission ID format", "data": nil})
	}

	// Fetch permission by ID
	var permission model.Permission
	if result := database.DB.First(&permission, id); result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return c.Status(404).JSON(fiber.Map{"status": "error", "message": "Permission not found", "data": nil})
		}
		return c.Status(500).JSON(fiber.Map{"status": "error", "message": "Error fetching permission", "data": result.Error.Error()})
	}

	// Respond with permission data
	return c.JSON(fiber.Map{"status": "success", "message": "Permission found", "data": permission})
}

// UpdatePermission updates a permission by ID.
func UpdatePermission(c *fiber.Ctx) error {
	// 1. Parse request body
	type UpdatePermission struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}

	var updateData UpdatePermission
	if err := c.BodyParser(&updateData); err != nil {
		return c.Status(400).JSON(fiber.Map{"status": "error", "message": "Invalid request body", "data": err.Error()})
	}

	// 2. Convert ID to integer and check for valid format
	idStr := c.Params("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"status": "error", "message": "Invalid permission ID format", "data": nil})
	}

	// 3. Fetch permission by ID
	var permission model.Permission
	if result := database.DB.First(&permission, id); result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return c.Status(404).JSON(fiber.Map{"status": "error", "message": "Permission not found", "data": nil})
		}
		return c.Status(500).JSON(fiber.Map{"status": "error", "message": "Error fetching permission", "data": result.Error.Error()})
	}

	// 4. Update permission details (using pointers for optional fields)
	if updateData.Name != "" {
		if err := permissionNameExists(c, updateData.Name); err != nil {
			return err
		}
		permission.Name = updateData.Name
	}

	if updateData.Description != "" {
		permission.Description = updateData.Description
	}

	// 5. Save permission changes
	if err := database.DB.Save(&permission).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"status": "error", "message": "Error updating permission", "data": err.Error()})
	}

	// 6. Respond with success message and updated permission data
	return c.JSON(fiber.Map{"status": "success", "message": "Permission updated successfully", "data": permission})
}

// DeletePermission deletes a permission by ID.
func DeletePermission(c *fiber.Ctx) error {
	idStr := c.Params("id")

	// Convert ID to integer and check for valid format
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"status": "error", "message": "Invalid permission ID format", "data": nil})
	}

	// Delete permission by ID (consider handling orphaned role permissions)
	if result := database.DB.Delete(&model.Permission{}, id); result.Error != nil {
		return c.Status(500).JSON(fiber.Map{"status": "error", "message": "Error deleting permission", "data": result.Error.Error()})
	}

	// Respond with success message
	return c.JSON(fiber.Map{"status": "success", "message": "Permission deleted successfully"})
}
