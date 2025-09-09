package handler

import (
	"daululoom-alamgir-server/database"
	"daululoom-alamgir-server/model"
	"errors"
	"fmt"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

// GetAllUsers retrieves a paginated list of users.
func GetAllUsers(c *fiber.Ctx) error {
	// Extract query parameters (optional)
	limitStr := c.Query("limit", "10") // Default limit to 10
	pageStr := c.Query("page", "1")    // Default page to 1

	var limit, page int
	var err error

	// Handle missing limit and page parameters
	if limitStr == "" {
		limit = -1 // Use -1 to indicate no limit
	} else {
		limit, err = strconv.Atoi(limitStr)
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"status": "error", "message": "Invalid limit parameter", "data": nil})
		}
	}

	if pageStr == "" {
		page = 1 // Default page remains 1
	} else {
		page, err = strconv.Atoi(pageStr)
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"status": "error", "message": "Invalid page parameter", "data": nil})
		}
	}

	// Calculate offset based on provided limit (or no offset for all users)
	var offset int
	if limit > 0 {
		offset = (page - 1) * limit
	}

	// Fetch users with pagination (if limit provided) or all users
	var users []model.User
	var result *gorm.DB

	if limit > 0 {
		result = database.DB.Preload("Roles").Limit(limit).Offset(offset).Find(&users)
	} else {
		// Fetch all users without pagination
		result = database.DB.Preload("Roles").Find(&users)
	}

	if result.Error != nil {
		return c.Status(500).JSON(fiber.Map{"status": "error", "message": "Error fetching users", "data": result.Error.Error()})
	}

	// Respond with user list and pagination information (optional)
	return c.JSON(fiber.Map{
		"status":  "success",
		"message": "Users retrieved",
		"data":    users,
		"total":   result.RowsAffected, // Total number of users (optional)
	})
}

// GetUser retrieves a user by ID.
func GetUser(c *fiber.Ctx) error {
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

	// Respond with user data
	return c.JSON(fiber.Map{"status": "success", "message": "User found", "data": user})
}

type NewUser struct {
	Username  string   `json:"username"`
	Email     string   `json:"email"`
	FirstName string   `json:"first_name"`
	LastName  string   `json:"last_name"`
	Password  string   `json:"password"`
	RoleIDs   []string `json:"role_ids"` // Optional field for assigning roles during creation
	Enabled   bool     `json:"enabled"`
}

// CreateUser godoc
// @Summary Create a New User
// @Description Creates a new user with the provided details, including optional role assignments.
// @Tags User
// @Accept json
// @Produce json
// @Param body body NewUser true "User creation payload"
// @Success 200 {object} map[string]interface{} "User created successfully"
// @Failure 400 {object} map[string]interface{} "Invalid request body or role ID"
// @Failure 500 {object} map[string]interface{} "Internal server error while creating user"
// @Router /user [post]
func CreateUser(c *fiber.Ctx) error {
	var newUser NewUser
	if err := c.BodyParser(&newUser); err != nil {
		return c.Status(400).JSON(fiber.Map{"status": "error", "message": "Invalid request body", "data": err.Error()})
	}

	// 2. Hash the password
	hashedPassword, err := HashPassword(newUser.Password) // Assuming HashPassword is defined elsewhere
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"status": "error", "message": "Error hashing password", "data": err.Error()})
	}

	// 3. Create the user with default enabled state
	user := model.User{
		Names:     fmt.Sprintf("%s %s", newUser.FirstName, newUser.LastName),
		Username:  newUser.Username,
		Email:     newUser.Email,
		Password:  hashedPassword,
		FirstName: newUser.FirstName,
		LastName:  newUser.LastName,
		Enabled:   newUser.Enabled, // Set enabled to true by default
	}

	// 4. Handle optional role assignment
	if len(newUser.RoleIDs) > 0 {
		var roles []model.Role
		for _, roleIDStr := range newUser.RoleIDs {
			// convert the roleID to uint
			roleID, err := strconv.Atoi(roleIDStr)
			if err != nil {
				return c.Status(400).JSON(fiber.Map{"status": "error", "message": "Invalid role ID format", "data": nil})
			}

			result := database.DB.First(&roles, roleID)
			if result.Error != nil {
				return c.Status(400).JSON(fiber.Map{"status": "error", "message": "Invalid role ID", "data": result.Error.Error()})
			}
			user.Roles = append(user.Roles, roles...)
		}
	}

	// 5. Create the user in the database
	if err := database.DB.Create(&user).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"status": "error", "message": "Error creating user", "data": err.Error()})
	}

	// 6. Respond with success message (limited user data optional)
	return c.JSON(fiber.Map{"status": "success", "message": "User created successfully"})
}

// UpdateUser updates a user by ID.
func UpdateUser(c *fiber.Ctx) error {
	// 1. Parse request body and extract ID
	type UpdateUserInput struct {
		Username  string   `json:"username"`
		Email     string   `json:"email"`
		FirstName string   `json:"first_name"`
		LastName  string   `json:"last_name"`
		Password  string   `json:"password"`
		RoleIDs   []string `json:"role_ids"` // Optional field to update user roles
		Enabled   *bool    `json:"enabled"`  // Optional field to enable/disable user
	}

	var updateData UpdateUserInput
	if err := c.BodyParser(&updateData); err != nil {
		return c.Status(400).JSON(fiber.Map{"status": "error", "message": "Invalid request body", "data": err.Error()})
	}
	idStr := c.Params("id")

	// 2. Convert ID to integer and check for valid format
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"status": "error", "message": "Invalid user ID format", "data": nil})
	}

	// 3. Fetch user by ID
	var user model.User
	if result := database.DB.Preload("Roles").First(&user, id); result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return c.Status(404).JSON(fiber.Map{"status": "error", "message": "User not found", "data": nil})
		}
		return c.Status(500).JSON(fiber.Map{"status": "error", "message": "Error fetching user", "data": result.Error.Error()})
	}

	// 4. Update user details (using pointers for optional fields)
	if updateData.Username != "" {
		user.Username = updateData.Username
	}
	if updateData.Email != "" {
		user.Email = updateData.Email
	}
	if updateData.FirstName != "" {
		user.FirstName = updateData.FirstName
	}
	if updateData.LastName != "" {
		user.LastName = updateData.LastName
	}

	// 5. Handle optional password update
	if updateData.Password != "" {
		hashedPassword, err := HashPassword(updateData.Password)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"status": "error", "message": "Error hashing password", "data": err.Error()})
		}
		user.Password = hashedPassword
	}

	// 6. Handle optional enabled update
	if updateData.Enabled != nil {
		user.Enabled = *updateData.Enabled
	}

	// 7. Update user roles (clear existing and add new if provided)
	if len(updateData.RoleIDs) > 0 {
		user.Roles = []model.Role{} // Clear existing roles
		var roles []model.Role
		for _, roleIDStr := range updateData.RoleIDs {
			// convert the roleID to uint
			roleID, err := strconv.Atoi(roleIDStr)
			if err != nil {
				return c.Status(400).JSON(fiber.Map{"status": "error", "message": "Invalid role ID format", "data": nil})
			}
			result := database.DB.First(&roles, roleID)
			if result.Error != nil {
				return c.Status(400).JSON(fiber.Map{"status": "error", "message": "Invalid role ID", "data": result.Error.Error()})
			}
			user.Roles = append(user.Roles, roles...)
		}
	}

	// 8. Save user changes
	if err := database.DB.Save(&user).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"status": "error", "message": "Error updating user", "data": err.Error()})
	}

	// 9. Respond with success message
	return c.JSON(fiber.Map{"status": "success", "message": "User updated successfully"})
}

// DeleteUser deletes a user by ID.
func DeleteUser(c *fiber.Ctx) error {
	// 1. Extract user ID from request path
	idStr := c.Params("id")

	// 2. Convert ID to integer and check for valid format
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"status": "error", "message": "Invalid user ID format", "data": nil})
	}

	// 3. Check if user exists before deletion
	var user model.User
	if result := database.DB.First(&user, id); result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return c.Status(404).JSON(fiber.Map{"status": "error", "message": "User not found", "data": nil})
		}
		return c.Status(500).JSON(fiber.Map{"status": "error", "message": "Error fetching user", "data": result.Error.Error()})
	}

	// 5. Delete the user
	if err := database.DB.Delete(&user).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"status": "error", "message": "Error deleting user", "data": err.Error()})
	}

	// 6. Respond with success message
	return c.JSON(fiber.Map{"status": "success", "message": "User deleted successfully", "data": nil})
}

// getUserByEmail retrieves a user by email from the database
func getUserByEmail(email string) (*model.User, error) {
	db := database.DB
	var user model.User
	if err := db.Where("email = ?", email).First(&user).Error; err != nil {
		return nil, err // Return nil user and actual error for other errors
	}

	return &user, nil // Return user and nil error if found
}
