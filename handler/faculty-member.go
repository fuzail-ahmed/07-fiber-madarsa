package handler

import (
	"daululoom-alamgir-server/database"
	"daululoom-alamgir-server/model"
	"daululoom-alamgir-server/utils"
	"fmt"

	"github.com/gofiber/fiber/v2"
)

// GetAllGetAllFacultyMembers query all faculty_members
func GetAllFacultyMember(c *fiber.Ctx) error {
	db := database.DB
	var faculty_members []model.FacultyMember
	db.Find(&faculty_members)
	return c.JSON(fiber.Map{"status": "success", "message": "All faculty_members", "data": faculty_members})
}

// GetAllGetAllFacultyMembersPublic query all faculty_members
func GetAllFacultyMembersPublic(c *fiber.Ctx) error {
	db := database.DB
	var faculty_members []model.FacultyMember
	db.Find(&faculty_members)
	lang := c.Params("lang")
	var faculty_members_lang []model.FacultyMemberLang
	if lang == "ur" {
		for _, faculty_member := range faculty_members {
			new_faculty_member := model.FacultyMemberLang{
				ID:                 faculty_member.ID,
				Name:               faculty_member.NameUr,
				ProfilePic:         faculty_member.ProfilePic,
				Speciality:         faculty_member.SpecialityUr,
				Subject1:           faculty_member.Subject1Ur,
				Subject1Percentage: faculty_member.Subject1Percentage,
				Subject2:           faculty_member.Subject2Ur,
				Subject2Percentage: faculty_member.Subject2Percentage,
				CreatedAt:          faculty_member.CreatedAt,
				UpdatedAt:          faculty_member.UpdatedAt,
			}
			faculty_members_lang = append(faculty_members_lang, new_faculty_member)
		}
	} else {
		for _, faculty_member := range faculty_members {
			new_faculty_member := model.FacultyMemberLang{
				ID:                 faculty_member.ID,
				Name:               faculty_member.Name,
				ProfilePic:         faculty_member.ProfilePic,
				Speciality:         faculty_member.Speciality,
				Subject1:           faculty_member.Subject1,
				Subject1Percentage: faculty_member.Subject1Percentage,
				Subject2:           faculty_member.Subject2,
				Subject2Percentage: faculty_member.Subject2Percentage,
				CreatedAt:          faculty_member.CreatedAt,
				UpdatedAt:          faculty_member.UpdatedAt,
			}
			faculty_members_lang = append(faculty_members_lang, new_faculty_member)
		}
	}

	return c.JSON(fiber.Map{"status": "success", "message": "All faculty_members", "data": faculty_members_lang})
}

// GetGetAllFacultyMember query faculty_member
func GetFacultyMember(c *fiber.Ctx) error {
	id := c.Params("id")
	db := database.DB
	var faculty_member model.FacultyMember
	db.Find(&faculty_member, id)
	if faculty_member.ID == 0 {
		return c.Status(404).JSON(fiber.Map{"status": "error", "message": "No faculty_member found with ID", "data": nil})

	}
	return c.JSON(fiber.Map{"status": "success", "message": "FacultyMember found", "data": faculty_member})
}

// CreateGetAllFacultyMember new faculty_member
func CreateFacultyMember(c *fiber.Ctx) error {
	// TODO: Validation

	// File upload
	filePath := ""
	file, fileErr := c.FormFile("profile_pic")
	if fileErr != nil {
		if fileErr.Error() != utils.ErrFiberFileMissing {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"status":  "error",
				"message": "Couldn't upload profile pic",
				"data":    fileErr.Error(),
			})
		}
	}

	if fileErr == nil {
		saveFileErr := c.SaveFile(file, fmt.Sprintf("uploads/faculty-member/%s", file.Filename))
		if saveFileErr != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"status":  "error",
				"message": "Couldn't upload profile pic",
				"data":    saveFileErr,
			})
		}
		filePath = fmt.Sprintf("uploads/faculty-member/%s", file.Filename)

	}
	// End: File Upload
	faculty_member := model.FacultyMember{
		Name:               c.FormValue("name"),
		NameUr:             c.FormValue("name_ur"),
		ProfilePic:         filePath,
		Speciality:         c.FormValue("speciality"),
		SpecialityUr:       c.FormValue("speciality_ur"),
		Subject1:           c.FormValue("subject1"),
		Subject1Ur:         c.FormValue("subject1_ur"),
		Subject1Percentage: c.FormValue("subject1_percentage"),
		Subject2:           c.FormValue("subject2"),
		Subject2Ur:         c.FormValue("subject2_ur"),
		Subject2Percentage: c.FormValue("subject2_percentage"),
	}
	db := database.DB
	db.Create(&faculty_member)
	return c.JSON(fiber.Map{"status": "success", "message": "Created faculty member", "data": faculty_member})
}

// DeleteGetAllFacultyMember delete faculty_member
func DeleteFacultyMember(c *fiber.Ctx) error {
	id := c.Params("id")
	db := database.DB

	var faculty_member model.FacultyMember
	db.First(&faculty_member, id)
	if faculty_member.ID == 0 {
		return c.Status(404).JSON(fiber.Map{"status": "error", "message": "No faculty member found with ID", "data": nil})

	}
	db.Delete(&faculty_member)
	return c.JSON(fiber.Map{"status": "success", "message": "Faculty member successfully deleted", "data": nil})
}
