package handler

import (
	"daululoom-alamgir-server/config"
	"daululoom-alamgir-server/database"
	"daululoom-alamgir-server/model"
	"errors"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt"
	"gorm.io/gorm"
)

// Login godoc
// @Summary User Login
// @Description Authenticate a user using their identity (email or username) and password.
// @Tags Auth
// @Accept json
// @Produce json
// @Param login body LoginInput true "User login credentials"
// @Success 200 {string} string "Redirects to the dashboard after successful login"
// @Failure 400 {object} error "Invalid request payload"
// @Failure 401 {object} error "Invalid credentials or user not found"
// @Failure 500 {object} error "Internal server error"
// @Router /login [post]
func Login(c *fiber.Ctx) error {
	// Parse input from request body
	var input LoginInput
	if err := c.BodyParser(&input); err != nil {
		// Handle parsing error
		return handleLoginError(c, fiber.StatusBadRequest, "login_request_failed")
	}

	// Retrieve identity and password from input
	identity := input.Identity
	pass := input.Password

	// Retrieve user by email
	user, err := getUserByEmail(identity)
	if err != nil {
		// Handle database error
		return handleLoginError(c, fiber.StatusInternalServerError, "database_error")
	}

	// Handle user not found
	if user == nil {
		return handleLoginError(c, fiber.StatusUnauthorized, "user_not_found")
	}

	// Create UserData struct
	ud := UserData{
		ID:       user.ID,
		Username: user.Username,
		Email:    user.Email,
		Password: user.Password,
		Name:     user.Names,
	}

	// Validate password
	if err := comparePasswords(pass, ud.Password); err != nil {
		return handleLoginError(c, fiber.StatusUnauthorized, "invalid_password")
	}

	// Create JWT token
	token := jwt.New(jwt.SigningMethodHS256)
	claims := token.Claims.(jwt.MapClaims)
	claims["username"] = ud.Username
	claims["name"] = ud.Name
	claims["email"] = ud.Email
	claims["user_id"] = ud.ID
	claims["exp"] = time.Now().Add(time.Hour * 12).Unix()

	// Sign JWT token
	t, err := token.SignedString([]byte(config.Config("SECRET")))
	if err != nil {
		// Handle token signing error
		return handleLoginError(c, fiber.StatusInternalServerError, "token_signing_error")
	}

	// Set token as cookie
	c.Cookie(&fiber.Cookie{
		Name:     "token",
		Value:    t,
		Path:     "/",
		Domain:   "localhost",
		HTTPOnly: true,
		Expires:  time.Now().Add(time.Hour * 12),
		// Secure: true,
	})

	// Redirect to dashboard on successful login
	return c.Redirect(config.Config("BASEURL") + "/da-admin/dashboard")
}

// Logout godoc
// @Summary User Logout
// @Description Logs out the user by clearing the authentication token cookie.
// @Tags Auth
// @Produce json
// @Success 302 {string} string "Redirects to the login page after successful logout"
// @Failure 500 {object} error "Internal server error"
// @Router /logout [get]
func Logout(c *fiber.Ctx) error {
	c.Cookie(&fiber.Cookie{
		Name:     "token",
		Path:     "/",
		Domain:   "localhost",
		HTTPOnly: true,
		Secure:   false,
		Expires:  time.Now().Add(-(time.Hour * 2)),
	})
	return c.Redirect(config.Config("BASEURL") + "/da-admin/login")
}

// Validate godoc
// @Summary Validate User Session
// @Description Validates the user's session using the JWT token stored in cookies.
// @Tags Auth
// @Accept json
// @Produce json
// @Success 200 {object} map[string]interface{} "Valid session with user details"
// @Failure 400 {object} map[string]interface{} "Invalid or malformed token"
// @Failure 401 {object} map[string]interface{} "Token expired"
// @Router /validate [get]
func Validate(c *fiber.Ctx) error {
	// Retrieve token from cookie
	token := c.Cookies("token")
	if token == "" {
		// Return error response for invalid token
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"status": "error", "message": "Invalid token", "data": nil})
	}

	// Parse and validate JWT token
	claims := jwt.MapClaims{}
	parsedToken, err := jwt.ParseWithClaims(token, &claims, func(t *jwt.Token) (interface{}, error) {
		return []byte(config.Config("SECRET")), nil
	})
	if err != nil || !parsedToken.Valid {
		// Return error response for invalid token
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"status": "error", "message": "Invalid token", "data": nil})
	}

	// Extract user information from claims
	name, _ := claims["name"].(string)
	email, _ := claims["email"].(string)
	exp, _ := claims["exp"].(float64)

	// Check if token has expired
	currentTime := time.Now().Unix()
	if int64(exp) < currentTime {
		// Return error response for expired token
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"status": "error", "message": "Token expired", "data": map[string]string{
			"name":     name,
			"email":    email,
			"redirect": config.Config("BASEURL") + "/da-admin/lockscreen",
		}})
	}

	// Return success response with user information
	return c.Status(fiber.StatusOK).JSON(fiber.Map{"status": "success", "message": "Valid session", "data": map[string]string{
		"name":  name,
		"email": email,
	}})
}

// ForgotPassword godoc
// @Summary Forgot Password
// @Description Sends a password reset email to the user with a unique reset token.
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body ForgotPasswordInput true "User Email for Password Reset"
// @Success 200 {object} map[string]interface{} "Password reset instructions sent successfully"
// @Failure 400 {object} map[string]interface{} "Invalid input"
// @Failure 404 {object} map[string]interface{} "User not found"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /forgot-password [post]
func ForgotPassword(c *fiber.Ctx) error {
	// Parse input from request body
	var input ForgotPasswordInput
	if err := c.BodyParser(&input); err != nil {
		// Handle parsing error
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"status": "error", "message": "Input error", "data": nil})
	}

	// Retrieve identity and password from input
	email := input.Email

	// Validate input (e.g., check if email is valid)

	// Check if the email exists in the database
	user, err := getUserByEmail(email)
	if err != nil {
		// Handle database error
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"status": "error", "message": "Database error", "data": nil})
	}

	if user == nil {
		// Handle user not found
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"status": "error", "message": "User not found", "data": nil})
	}

	// Generate a unique token for password reset (optional)
	resetToken := generateResetToken()

	// Save the reset token in the database (optional)
	// Save the reset token in the database
	user.ResetPasswordToken = resetToken
	if err := database.DB.Save(&user).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"status": "error", "message": "Error saving reset token", "data": nil})
	}

	// Send an email with password reset instructions containing the reset token
	if err := sendResetEmail(user.Email, resetToken); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"status": "error", "message": "Error sending reset email", "data": nil})
	}

	// Return success response
	return c.Status(fiber.StatusOK).JSON(fiber.Map{"status": "success", "message": "Password reset instructions sent", "data": nil})
}

// ResetPassword godoc
// @Summary Reset Password
// @Description Resets the user's password using a valid reset token.
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body ResetPasswordInput true "Reset Token and New Password"
// @Success 200 {object} map[string]interface{} "Password updated successfully"
// @Failure 400 {object} map[string]interface{} "Invalid or expired reset token"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /reset-password [post]
func ResetPassword(c *fiber.Ctx) error {
	// Parse input from request body
	var input ResetPasswordInput
	if err := c.BodyParser(&input); err != nil {
		// Handle parsing error
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"status": "error", "message": "Input error", "data": nil})
	}

	// Retrieve identity and password from input
	token := input.Token
	newPassword := input.Password

	// Fetch user by reset token
	var user model.User
	if err := database.DB.Where("reset_password_token = ?", token).First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			// Handle invalid or expired token
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"status": "error", "message": "Invalid or expired reset token", "data": nil})
		}
		// Handle database error
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"status": "error", "message": "Database error", "data": nil})
	}

	// Check password is not empty
	if newPassword == "" {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"status": "error", "message": "Password can not be empty", "data": nil})
	}

	// Hash the new password
	hashedPassword, err := HashPassword(newPassword)
	if err != nil {
		// Handle hashing error
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"status": "error", "message": "Error hashing password", "data": nil})
	}

	// Update user's password with the new hashed password
	user.Password = hashedPassword
	user.ResetPasswordToken = "" // Clear the reset token

	// Save the updated user in the database
	if err := database.DB.Save(&user).Error; err != nil {
		// Handle database error
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"status": "error", "message": "Error updating password", "data": nil})
	}

	// Return success response
	return c.Status(fiber.StatusOK).JSON(fiber.Map{"status": "success", "message": "Password updated successfully", "data": nil})
}

// GetUserProfile godoc
// @Summary Get User Profile
// @Description Retrieves the profile information of an authenticated user using a valid JWT token.
// @Tags User
// @Accept json
// @Produce json
// @Success 200 {object} map[string]interface{} "User profile retrieved successfully"
// @Failure 400 {object} map[string]interface{} "Invalid token"
// @Failure 404 {object} map[string]interface{} "User not found"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /user/profile [get]

func GetUserProfile(c *fiber.Ctx) error {
	// Retrieve token from cookie
	token := c.Cookies("token")
	if token == "" {
		// Return error response for invalid token
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"status": "error", "message": "Invalid token", "data": nil})
	}

	// Parse and validate JWT token
	claims := jwt.MapClaims{}
	parsedToken, err := jwt.ParseWithClaims(token, &claims, func(t *jwt.Token) (interface{}, error) {
		return []byte(config.Config("SECRET")), nil
	})
	if err != nil || !parsedToken.Valid {
		// Return error response for invalid token
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"status": "error", "message": "Invalid token", "data": nil})
	}

	email, _ := claims["email"].(string)

	// Find user by email from database
	var user model.User
	result := database.DB.Where("email = ?", email).First(&user)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"status":  "error",
				"message": "User not found",
			})
		}
		// Handle other potential errors
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "error",
			"message": "Error fetching user profile",
		})
	}

	// Build user profile response
	profile := map[string]interface{}{
		"fullName":  user.Names,
		"firstName": user.FirstName,
		"lastName":  user.LastName,
		"email":     user.Email,
		"roles":     make([]string, 0), // Initialize empty roles slice
	}

	// Fetch and add user roles to the profile
	if err := database.DB.Model(&user).Preload("Roles").First(&user).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "error",
			"message": "Error fetching user roles",
		})
	}
	for _, role := range user.Roles {
		profile["roles"] = append(profile["roles"].([]string), role.Name)
	}

	return c.JSON(fiber.Map{"status": "success", "message": "User found", "data": profile})
}

// validatePasswordUpdate validates the user input for password update
func validatePasswordUpdate(input UpdatePasswordInput) error {
	if input.CurrentPassword == "" {
		return errors.New("current password is required")
	}

	if input.NewPassword == "" {
		return errors.New("new password is required")
	}

	if input.NewPassword != input.ConfirmPassword {
		return errors.New("new password and confirm password do not match")
	}

	// You can add additional password complexity checks here

	return nil
}

// UpdatePassword godoc
// @Summary Update User Password
// @Description Updates the user's password using their current password and a valid JWT token for authentication.
// @Tags User
// @Accept json
// @Produce json
// @Param Authorization header string true "JWT Token in Cookie"
// @Param body body UpdatePasswordInput true "Password Update Payload"
// @Success 200 {object} map[string]interface{} "Password updated successfully"
// @Failure 400 {object} map[string]interface{} "Invalid token or input format"
// @Failure 401 {object} map[string]interface{} "Incorrect current password"
// @Failure 404 {object} map[string]interface{} "User not found"
// @Failure 422 {object} map[string]interface{} "Validation error"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /user/password [put]
func UpdatePassword(c *fiber.Ctx) error {
	// 1. Retrieve and validate JWT token from cookie
	token := c.Cookies("token")
	if token == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Invalid token",
			"data":    nil,
		})
	}

	claims := jwt.MapClaims{}
	parsedToken, err := jwt.ParseWithClaims(token, &claims, func(t *jwt.Token) (interface{}, error) {
		return []byte(config.Config("SECRET")), nil
	})
	if err != nil || !parsedToken.Valid {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Invalid token",
			"data":    nil,
		})
	}

	email, ok := claims["email"].(string)
	if !ok {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{
			"status":  "error",
			"message": "Error retrieving email from token",
			"data":    nil,
		})
	}

	var input UpdatePasswordInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Invalid input format",
			"data":    nil,
		})
	}

	// 3. Validate input data
	if err := validatePasswordUpdate(input); err != nil {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{
			"status":  "error",
			"message": err.Error(),
			"data":    nil,
		})
	}

	// 4. Fetch user by email
	var user model.User
	if err := database.DB.Where("email = ?", email).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"status":  "error",
				"message": "User not found",
				"data":    nil,
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "error",
			"message": "Database error",
			"data":    nil,
		})
	}

	// 5. Compare current password
	if err := comparePasswords(input.CurrentPassword, user.Password); err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"status":  "error",
			"message": "Incorrect current password",
			"data":    nil,
		})
	}

	// 6. Hash the new password
	hashedPassword, err := HashPassword(input.NewPassword)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "error",
			"message": "Error hashing password",
			"data":    nil,
		})
	}

	// 7. Update user's password
	user.Password = hashedPassword
	if err := database.DB.Save(&user).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "error",
			"message": "Error updating password",
			"data":    nil,
		})
	}

	c.Cookie(&fiber.Cookie{
		Name:     "token",
		Path:     "/",
		Domain:   "localhost",
		HTTPOnly: true,
		Secure:   false,
		Expires:  time.Now().Add(-(time.Hour * 2)),
	})

	// 8. Return success response
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":   "success",
		"message":  "Password updated successfully",
		"data":     nil,
		"redirect": "/da-admin/login",
	})
}
