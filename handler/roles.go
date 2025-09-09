package handler

import (
	"daululoom-alamgir-server/database"
	"daululoom-alamgir-server/model"
	"errors"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

// CreateRole creates a new role.
func CreateRole(c *fiber.Ctx) error {
	// 1. Parse request body
	type NewRole struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}

	var newRole NewRole
	if err := c.BodyParser(&newRole); err != nil {
		return c.Status(400).JSON(fiber.Map{"status": "error", "message": "Invalid request body", "data": err.Error()})
	}

	// 2. Create the role in the database
	role := model.Role{
		Name:        newRole.Name,
		Description: newRole.Description,
	}
	if err := database.DB.Create(&role).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"status": "error", "message": "Error creating role", "data": err.Error()})
	}

	// 3. Respond with success message and role data
	return c.JSON(fiber.Map{"status": "success", "message": "Role created successfully", "data": role})
}

// GetRole retrieves a role by ID.
func GetRole(c *fiber.Ctx) error {
	idStr := c.Params("id")

	// Convert ID to integer and check for valid format
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"status": "error", "message": "Invalid role ID format", "data": nil})
	}

	// Fetch role by ID
	var role model.Role
	if result := database.DB.Find(&role, id); result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return c.Status(404).JSON(fiber.Map{"status": "error", "message": "Role not found", "data": nil})
		}
		return c.Status(500).JSON(fiber.Map{"status": "error", "message": "Error fetching role", "data": result.Error.Error()})
	}

	// Respond with role data
	return c.JSON(fiber.Map{"status": "success", "message": "Role found", "data": role})
}

// GetAllRoles retrieves all roles.
func GetAllRoles(c *fiber.Ctx) error {
	var roles []model.Role
	if result := database.DB.Preload("Permissions").Find(&roles); result.Error != nil {
		return c.Status(500).JSON(fiber.Map{"status": "error", "message": "Error fetching roles", "data": result.Error.Error()})
	}

	// Respond with list of roles
	return c.JSON(fiber.Map{"status": "success", "message": "Roles retrieved", "data": roles})
}

// UpdateRole updates a role by ID.
func UpdateRole(c *fiber.Ctx) error {
	// 1. Parse request body
	type UpdateRole struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}

	var updateData UpdateRole
	if err := c.BodyParser(&updateData); err != nil {
		return c.Status(400).JSON(fiber.Map{"status": "error", "message": "Invalid request body", "data": err.Error()})
	}
	idStr := c.Params("id")

	// 2. Convert ID to integer and check for valid format
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"status": "error", "message": "Invalid role ID format", "data": nil})
	}

	// 3. Fetch role by ID
	var role model.Role
	if result := database.DB.First(&role, id); result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return c.Status(404).JSON(fiber.Map{"status": "error", "message": "Role not found", "data": nil})
		}
		return c.Status(500).JSON(fiber.Map{"status": "error", "message": "Error fetching role", "data": result.Error.Error()})
	}

	// 4. Update role details (using pointers for optional fields)
	if updateData.Name != "" {
		role.Name = updateData.Name
	}
	if updateData.Description != "" {
		role.Description = updateData.Description
	}

	// 5. Save role changes
	if err := database.DB.Save(&role).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"status": "error", "message": "Error updating role", "data": err.Error()})
	}

	// 6. Respond with success message and updated role data
	return c.JSON(fiber.Map{"status": "success", "message": "Role updated successfully", "data": role})
}

// DeleteRole deletes a role by ID.
func DeleteRole(c *fiber.Ctx) error {
	idStr := c.Params("id")

	// Convert ID to integer and check for valid format
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"status": "error", "message": "Invalid role ID format", "data": nil})
	}

	// Delete role by ID (consider handling orphaned user roles)
	if result := database.DB.Delete(&model.Role{}, id); result.Error != nil {
		return c.Status(500).JSON(fiber.Map{"status": "error", "message": "Error deleting role", "data": result.Error.Error()})
	}

	// Respond with success message
	return c.JSON(fiber.Map{"status": "success", "message": "Role deleted successfully"})
}

// GetRolesByUserID retrieves all roles associated with a user by ID.
func GetRolesByUserID(c *fiber.Ctx) error {
	idStr := c.Params("id")

	// Convert ID to integer and check for valid format
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"status": "error", "message": "Invalid user ID format", "data": nil})
	}

	// Fetch user by ID (including preloaded roles)
	var user model.User
	if result := database.DB.Preload("Roles").First(&user, id); result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return c.Status(404).JSON(fiber.Map{"status": "error", "message": "User not found", "data": nil})
		}
		return c.Status(500).JSON(fiber.Map{"status": "error", "message": "Error fetching user", "data": result.Error.Error()})
	}

	// Respond with user's roles
	return c.JSON(fiber.Map{"status": "success", "message": "User roles retrieved", "data": user.Roles})
}

// GetUsersByRoleID retrieves all users associated with a specific role by ID.
func GetUsersByRoleID(c *fiber.Ctx) error {
	idStr := c.Params("id")

	// Convert ID to integer and check for valid format
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"status": "error", "message": "Invalid role ID format", "data": nil})
	}

	// Fetch users with the specified role ID (including preloaded roles)
	var users []model.User
	if result := database.DB.Preload("Roles").Where("roles.id = ?", id).Find(&users); result.Error != nil {
		return c.Status(500).JSON(fiber.Map{"status": "error", "message": "Error fetching users", "data": result.Error.Error()})
	}

	// Respond with list of users with the specified role
	return c.JSON(fiber.Map{"status": "success", "message": "Users with role retrieved", "data": users})
}

type NewRolePermission struct {
	RoleID        string   `json:"role_id"`
	PermissionIDs []string `json:"permission_ids"`
}

// handler function to save permissions for a role
func SaveRolePermissions(c *fiber.Ctx) error {
	// 1. Parse request body
	var data NewRolePermission
	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}

	// 2. Validate data
	if data.RoleID == "" || len(data.PermissionIDs) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "missing required fields"})
	}

	// 4. Find the role
	var role model.Role
	err = database.DB.Preload("Permissions").First(&role, "id = ?", data.RoleID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "role not found"})
	} else if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	// 5. Delete existing permissions (if any)
	err = database.DB.Model(&role).Association("Permissions").Clear()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	// 6. Convert permission IDs to slice of Permission objects
	var permissions []model.Permission
	for _, permissionID := range data.PermissionIDs {
		var permission model.Permission
		err := database.DB.First(&permission, "id = ?", permissionID).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "permission not found"})
		} else if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}
		permissions = append(permissions, permission)
	}

	// 7. Save the updated role with new permissions
	role.Permissions = permissions
	err = database.DB.Save(&role).Error
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	// 8. Success response
	return c.Status(fiber.StatusOK).JSON(fiber.Map{"message": "permissions saved successfully"})
}
