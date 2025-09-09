package handler

import (
	"daululoom-alamgir-server/config"
	"errors"
	"fmt"
	"log"
	"net/smtp"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

// sendResetEmail sends an email with password reset instructions containing the reset token
func sendResetEmail(email, resetToken string) error {
	from := config.Config("BASEURL")
	password := config.Config("BASEURL")

	to := []string{email}
	subject := "Password Reset Instructions"
	body := fmt.Sprintf("To reset your password, click the following link: %s/da-admin/reset-password?token=%s", config.Config("BASEURL"), resetToken)

	msg := "From: " + from + "\n" +
		"To: " + strings.Join(to, ",") + "\n" +
		"Subject: " + subject + "\n\n" +
		body
	log.Println(msg)
	err := smtp.SendMail("smtp.gmail.com:587",
		smtp.PlainAuth("", from, password, "smtp.gmail.com"),
		from, to, []byte(msg))

	if err != nil {
		return err
	}
	return nil
}

// generateResetToken generates a unique token for password reset
func generateResetToken() string {
	// Generate a random UUID
	token := uuid.New().String()
	return token
}

// handleLoginError redirects to login page with error code
func handleLoginError(c *fiber.Ctx, status int, errorCode string) error {
	return c.Redirect(fmt.Sprintf("%s/da-admin/login?code=%d&error=%s", config.Config("BASEURL"), status, errorCode))
}

// comparePasswords compares a plain text password with a hashed password
func comparePasswords(plainPassword, hashedPassword string) error {
	err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(plainPassword))
	if err != nil {
		return errors.New("incorrect password")
	}
	return nil
}

// HashPassword hashes a plain text password using bcrypt
func HashPassword(password string) (string, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), 14)
	if err != nil {
		return "", fmt.Errorf("error hashing password: %w", err)
	}
	return string(hashedPassword), nil
}
