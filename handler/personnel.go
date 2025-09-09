package handler

import (
	"daululoom-alamgir-server/database"
	"daululoom-alamgir-server/model"
	"daululoom-alamgir-server/utils"
	"errors"
	"fmt"
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

// GetAllPersonnel retrieves all personnel from the database
func GetAllPersonnel(c *fiber.Ctx) error {
	db := database.DB
	var personnel []model.Personnel
	db.Find(&personnel)
	return c.JSON(fiber.Map{"status": "success", "message": "All personnel", "data": personnel})
}

// GetPersonnel retrieves a specific personnel by its ID from the database
func GetPersonnel(c *fiber.Ctx) error {
	id := c.Params("id")
	db := database.DB
	var personnel model.Personnel
	db.Find(&personnel, id)
	if personnel.ID == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"status": "error", "message": "No personnel found with ID", "data": nil})
	}
	return c.JSON(fiber.Map{"status": "success", "message": "Personnel found", "data": personnel})
}

func CreatePersonnel(c *fiber.Ctx) error {
	// 1. Extract form data and handle missing fields
	name := c.FormValue("name")
	if name == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Missing required field: name",
		})
	}

	role := c.FormValue("role")
	if role == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Missing required field: role",
		})
	}

	status := c.FormValue("status")
	if status == "" {
		status = "INACTIVE"
	}

	nameUr := c.FormValue("name_ur")
	if nameUr == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Missing required field: name_ur",
		})
	}

	roleUr := c.FormValue("role_ur")
	if roleUr == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Missing required field: role_ur",
		})
	}

	// 2. Handle file upload with proper error checking
	var filePath *string
	file, err := c.FormFile("personnel_image")
	if err != nil {
		if err.Error() != utils.ErrFiberFileMissing {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"status":  "error",
				"message": "Internal server error during file upload",
			})
		}
		// File not present, continue without image
	} else {
		filePath = new(string) // Allocate memory for pointer
		saveErr := c.SaveFile(file, fmt.Sprintf("uploads/personnel-image/%s", file.Filename))
		if saveErr != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"status":  "error",
				"message": "Failed to save uploaded image",
			})
		}
		*filePath = fmt.Sprintf("uploads/personnel-image/%s", file.Filename)
	}

	// 3. Extract other form data and handle optional fields
	subjects := c.FormValue("subjects")
	dob := c.FormValue("dob")
	dop := c.FormValue("dop")
	history := c.FormValue("history")
	notes := c.FormValue("notes")

	subjects_ur := c.FormValue("subjects_ur")
	dob_ur := c.FormValue("dob_ur")
	dop_ur := c.FormValue("dop_ur")
	history_ur := c.FormValue("history_ur")
	notes_ur := c.FormValue("notes_ur")

	// 4. Create Personnel struct with pointers for Urdu fields
	personnel := model.Personnel{
		Name:           name,
		Status:         status,
		Role:           role,
		PersonnelImage: filePath,
		Subjects:       &subjects,
		DateOfBirth:    &dob,
		DateOfPassing:  &dop,
		History:        &history,
		Notes:          &notes,

		NameUr:          nameUr,
		RoleUr:          roleUr,
		SubjectsUr:      &subjects_ur,
		DateOfBirthUr:   &dob_ur,
		DateOfPassingUr: &dop_ur,
		HistoryUr:       &history_ur,
		NotesUr:         &notes_ur,
	}

	// 5. Database interaction with proper error handling
	db := database.DB
	err = db.Create(&personnel).Error
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "error",
			"message": "Error creating personnel in database",
			"data":    err.Error(),
		})
	}

	// 6. Success response with created personnel data
	return c.JSON(fiber.Map{
		"status":  "success",
		"message": "Created personnel",
		"data":    personnel,
	})
}

// UpdatePersonnel modify personnel and saves it to the database
func UpdatePersonnel(c *fiber.Ctx) error {
	// 1. Get personnel ID and existing data
	id := c.Params("id")
	var personnel model.Personnel
	err := database.DB.First(&personnel, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"status":  "error",
				"message": "Personnel not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "error",
			"message": "Error retrieving personnel",
			"data":    err.Error(),
		})
	}

	// 2. Update personnel details from form data
	personnel.Name = c.FormValue("name", personnel.Name)       // Use default if missing
	personnel.Role = c.FormValue("role", personnel.Role)       // Use default if missing
	personnel.Status = c.FormValue("status", personnel.Status) // Use default if missing

	// 3. Update optional fields with nil check
	if notes := c.FormValue("notes"); notes != "" {
		personnel.Notes = &notes
	} else {
		personnel.Notes = nil // Set to nil if empty
	}

	if subject := c.FormValue("subject"); subject != "" {
		personnel.Subjects = &subject
	} else {
		personnel.Subjects = nil // Set to nil if empty
	}

	if dob := c.FormValue("dob"); dob != "" {
		personnel.DateOfBirth = &dob
	} else {
		personnel.DateOfBirth = nil // Set to nil if empty
	}

	if dop := c.FormValue("dop"); dop != "" {
		personnel.DateOfPassing = &dop
	} else {
		personnel.DateOfPassing = nil // Set to nil if empty
	}

	if history := c.FormValue("history"); history != "" {
		personnel.History = &history
	} else {
		personnel.History = nil // Set to nil if empty
	}

	// 4. Update UR fields (assuming form data has UR fields)
	personnel.NameUr = c.FormValue("name_ur")
	personnel.RoleUr = c.FormValue("role_ur")

	if notesUr := c.FormValue("notes_ur"); notesUr != "" {
		personnel.NotesUr = &notesUr
	} else {
		personnel.NotesUr = nil // Set to nil if empty
	}

	if subjectUr := c.FormValue("subjects_ur"); subjectUr != "" {
		personnel.SubjectsUr = &subjectUr
	} else {
		personnel.SubjectsUr = nil // Set to nil if empty
	}

	if dobUr := c.FormValue("dob_ur"); dobUr != "" {
		personnel.DateOfBirthUr = &dobUr
	} else {
		personnel.DateOfBirthUr = nil // Set to nil if empty
	}

	if dopUr := c.FormValue("dop_ur"); dopUr != "" {
		personnel.DateOfPassingUr = &dopUr
	} else {
		personnel.DateOfPassingUr = nil // Set to nil if empty
	}

	if historyUr := c.FormValue("history_ur"); historyUr != "" {
		personnel.HistoryUr = &historyUr
	} else {
		personnel.HistoryUr = nil // Set to nil if empty
	}

	// 5. Data Validation (Optional)
	// validate := validator.New()
	// err = validate.Struct(&personnel)
	// if err != nil {
	// 	return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
	// 		"status":  "error",
	// 		"message": "Validation failed",
	// 		"data":    err.Error(),
	// 	})
	// }

	// File upload logic
	oldImagePath := personnel.PersonnelImage
	file, fileErr := c.FormFile("personnel_image")
	if fileErr != nil {
		if fileErr.Error() != utils.ErrFiberFileMissing {
			fmt.Println(fileErr.Error())
		}
	}

	if fileErr == nil {
		saveFileErr := c.SaveFile(file, fmt.Sprintf("uploads/personnel-image/%s", file.Filename))
		if saveFileErr != nil {
			fmt.Println(saveFileErr)
		}
		log.Println("New image uploaded successfully")
		newFilePath := fmt.Sprintf("uploads/personnel-image/%s", file.Filename)
		personnel.PersonnelImage = &newFilePath

		// Delete previous file if a new file is uploaded
		if saveFileErr == nil {
			err = os.Remove(*oldImagePath)
			if err != nil {
				log.Println("Error deleting old image: ", err.Error())
			}
			log.Println("Old image deleted successfully")
		}
	}

	// Save updated personnel data
	err = database.DB.Save(&personnel).Error
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "error",
			"message": "Error updating personnel",
			"data":    err.Error(),
		})
	}

	// Return success response
	return c.JSON(fiber.Map{"status": "success", "message": "Updated personnel", "data": personnel})
}

// DeletePersonnel deletes a personnel by its ID from the database
func DeletePersonnel(c *fiber.Ctx) error {
	id := c.Params("id")
	db := database.DB
	var personnel model.Personnel
	db.First(&personnel, id)
	if personnel.ID == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"status": "error", "message": "No personnel found with ID", "data": nil})
	}
	db.Delete(&personnel)
	return c.JSON(fiber.Map{"status": "success", "message": "Personnel successfully deleted", "data": nil})
}
