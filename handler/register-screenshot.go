package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"daululoom-alamgir-server/config"
	"daululoom-alamgir-server/database"
	"daululoom-alamgir-server/model"
	"daululoom-alamgir-server/utils"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// CreateUserPaymentReceipt creates a new user payment receipt
func CreateUserPaymentReceipt(c *fiber.Ctx) error {
	// Validate input
	if err := validateUserPaymentReceiptInput(c); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": err.Error(),
		})
	}

	// Sanitize input
	userPaymentReceipt := sanitizeUserPaymentReceiptInput(c)

	// File upload
	filePath, err := uploadFile(c)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "error",
			"message": "Failed to upload screenshot",
		})
	}
	userPaymentReceipt.Screenshot = filePath

	// Save the user payment receipt to the database
	db := database.DB
	result := db.Create(&userPaymentReceipt)
	if result.Error != nil {
		log.Println(result.Error)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "error",
			"message": "Failed to create user payment receipt",
		})
	}

	// Remove sensitive information from the response
	userPaymentReceipt.AdharCardNumber = "" // Remove AdharCardNumber from the response

	return c.JSON(fiber.Map{
		"status":  "success",
		"message": "User payment receipt created successfully",
		"data":    userPaymentReceipt,
	})
}

// validateUserPaymentReceiptInput validates the input fields for creating user payment receipt
func validateUserPaymentReceiptInput(c *fiber.Ctx) error {
	// Check required fields
	requiredFields := []string{"fullName", "address", "pinCode", "whatsappMobileNo", "age", "email", "education", "profession", "organizations", "paymentMethod"}
	for _, field := range requiredFields {
		if c.FormValue(field) == "" {
			return fmt.Errorf("'%s' is a required field", field)
		}
	}

	// Check age format
	age, err := strconv.Atoi(c.FormValue("age"))
	if err != nil || age <= 0 {
		return fmt.Errorf("'age' must be a positive integer")
	}

	// You can add more validation rules for other fields if needed
	// File validation
	file, err := c.FormFile("screenshot")
	if err != nil {
		if err.Error() != utils.ErrFiberFileMissing {
			return fmt.Errorf("failed to upload screenshot: %s", err.Error())
		}
	} else {
		// Check file size
		maxFileSize := 10 << 20 // 10 MB
		if file.Size > int64(maxFileSize) {
			return fmt.Errorf("file size exceeds the limit of 10MB")
		}

		// Check file format (for example, only allow PNG and JPEG)
		allowedFormats := map[string]bool{"image/png": true, "image/jpeg": true}
		if !allowedFormats[file.Header["Content-Type"][0]] {
			return fmt.Errorf("unsupported file format. Only PNG and JPEG formats are allowed")
		}
	}

	// Validate recaptcha
	err = CheckRecaptcha(c)
	if err != nil {
		return err
	}

	return nil
}

type SiteVerifyResponse struct {
	Success     bool      `json:"success"`
	Score       float64   `json:"score"`
	Action      string    `json:"action"`
	ChallengeTS time.Time `json:"challenge_ts"`
	Hostname    string    `json:"hostname"`
	ErrorCodes  []string  `json:"error-codes"`
}

func CheckRecaptcha(c *fiber.Ctx) error {
	recaptchaResponse := c.FormValue("recaptcha")
	if recaptchaResponse == "" {
		return fmt.Errorf("reCAPTCHA response is required")
	}
	recaptchaSecret := config.Config("RECAPTCHA_KEY")

	req, err := http.NewRequest(http.MethodPost, "https://www.google.com/recaptcha/api/siteverify", nil)
	if err != nil {
		return err
	}

	// Add necessary request parameters.
	q := req.URL.Query()
	q.Add("secret", recaptchaSecret)
	q.Add("response", recaptchaResponse)
	req.URL.RawQuery = q.Encode()

	// Make request
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	// Decode response.
	var body SiteVerifyResponse
	if err = json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return err
	}
	// log.Printf("response: %v\n", body)

	// Check recaptcha verification success.
	if !body.Success {
		return errors.New("unsuccessful recaptcha verify request")
	}

	return nil
}

// sanitizeUserPaymentReceiptInput sanitizes the input fields for creating user payment receipt
func sanitizeUserPaymentReceiptInput(c *fiber.Ctx) model.UserPaymentReceipt {
	var userPaymentReceipt model.UserPaymentReceipt
	userPaymentReceipt.FullName = c.FormValue("fullName")
	userPaymentReceipt.Address = c.FormValue("address")
	userPaymentReceipt.PinCode = c.FormValue("pinCode")
	userPaymentReceipt.WhatsappMobileNo = c.FormValue("whatsappMobileNo")
	age, _ := strconv.Atoi(c.FormValue("age"))
	userPaymentReceipt.Age = age
	userPaymentReceipt.Email = c.FormValue("email")
	userPaymentReceipt.Education = c.FormValue("education")
	userPaymentReceipt.Profession = c.FormValue("profession")
	userPaymentReceipt.Organizations = c.FormValue("organizations")
	userPaymentReceipt.AdharCardNumber = c.FormValue("adharCardNumber")
	userPaymentReceipt.PaymentMethod = c.FormValue("paymentMethod")
	return userPaymentReceipt
}

// uploadFile handles the file upload
func uploadFile(c *fiber.Ctx) (string, error) {
	file, err := c.FormFile("screenshot")
	if err != nil {
		if err.Error() != utils.ErrFiberFileMissing {
			return "", err
		}
	}
	if file != nil {
		// Generate a unique filename using UUID
		uuidFilename := uuid.New().String() + ".png" // Change extension based on the image format
		filePath := fmt.Sprintf("uploads/user-payment-receipt/%s", uuidFilename)
		if err := c.SaveFile(file, filePath); err != nil {
			return "", err
		}
		return filePath, nil
	}
	return "", nil
}

func GetAllUserPaymentReceipts(c *fiber.Ctx) error {
	// Get pagination parameters (defaults to showing all)
	page, err := strconv.Atoi(c.Query("page", "0"))
	if err != nil || page <= 0 {
		page = 0 // Show all if invalid or not given
	}
	limit, err := strconv.Atoi(c.Query("limit", "0"))
	if err != nil || limit <= 0 {
		limit = 0 // Show all if invalid or not given
	}

	// No need to validate page and limit since we handle negative/zero values

	db := database.DB
	var receipts []model.UserPaymentReceipt

	// Apply pagination logic (use Find if no limit specified)
	if limit == 0 {
		result := db.Find(&receipts)
		if result.Error != nil {
			return c.JSON(fiber.Map{"status": "fail", "message": result.Error.Error(), "data": nil})
		}
	} else {
		// Calculate offset based on page and limit (offset is 0 for page 0)
		offset := page * limit
		result := db.Limit(limit).Offset(offset).Find(&receipts)
		if result.Error != nil {
			return c.JSON(fiber.Map{"status": "fail", "message": result.Error.Error(), "data": nil})
		}
	}

	// Loop through receipts and remove AdharCardNumber
	for i := range receipts {
		receipts[i].AdharCardNumber = ""
	}

	return c.JSON(fiber.Map{"status": "success", "message": "All user payment receipts", "data": receipts})
}
