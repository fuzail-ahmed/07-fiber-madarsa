package handler

import (
	"daululoom-alamgir-server/database"
	"daululoom-alamgir-server/model"
	"daululoom-alamgir-server/utils"
	"fmt"

	"github.com/gofiber/fiber/v2"
)

// GetAllTestimonials query all testimonials
func GetAllTestimonials(c *fiber.Ctx) error {
	db := database.DB
	var testimonials []model.Testimonials
	result := db.Find(&testimonials)
	if result.Error != nil {
		return c.JSON(fiber.Map{"status": "fail", "message": result.Error.Error(), "data": nil})
	}
	return c.JSON(fiber.Map{"status": "success", "message": "All testimonials", "data": testimonials})
}

// GetAllTestimonialsPublic query all testimonials
func GetAllTestimonialsPublic(c *fiber.Ctx) error {
	db := database.DB
	var testimonials []model.Testimonials
	db.Find(&testimonials)

	lang := c.Params("lang")
	var testimonials_lang []model.TestimonialsLang
	if lang == "ur" {
		for _, testimonial := range testimonials {
			new_testimonial := model.TestimonialsLang{
				ID:          testimonial.ID,
				Img:         testimonial.Img,
				ImgAlt:      testimonial.ImgAltUr,
				Name:        testimonial.NameUr,
				Designation: testimonial.DesignationUr,
				Comment:     testimonial.CommentUr,
				CreatedAt:   testimonial.CreatedAt,
				UpdatedAt:   testimonial.UpdatedAt,
			}
			testimonials_lang = append(testimonials_lang, new_testimonial)
		}
	} else {
		for _, testimonial := range testimonials {
			new_testimonial := model.TestimonialsLang{
				ID:          testimonial.ID,
				Img:         testimonial.Img,
				ImgAlt:      testimonial.ImgAlt,
				Name:        testimonial.Name,
				Designation: testimonial.Designation,
				Comment:     testimonial.Comment,
				CreatedAt:   testimonial.CreatedAt,
				UpdatedAt:   testimonial.UpdatedAt,
			}
			testimonials_lang = append(testimonials_lang, new_testimonial)
		}
	}

	return c.JSON(fiber.Map{"status": "success", "message": "All testimonials", "data": testimonials_lang})
}

// GetTestimonials query testimonials
func GetTestimonials(c *fiber.Ctx) error {
	id := c.Params("id")
	db := database.DB
	var testimonials model.Testimonials
	db.Find(&testimonials, id)
	if testimonials.ID == 0 {
		return c.Status(404).JSON(fiber.Map{"status": "error", "message": "No testimonials found with ID", "data": nil})

	}
	return c.JSON(fiber.Map{"status": "success", "message": "Testimonials found", "data": testimonials})
}

// CreateTestimonials new testimonials
func CreateTestimonials(c *fiber.Ctx) error {
	// TODO: Validation

	// File upload
	filePath := ""
	file, fileErr := c.FormFile("img")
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
		saveFileErr := c.SaveFile(file, fmt.Sprintf("uploads/testimonials/%s", file.Filename))
		if saveFileErr != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"status":  "error",
				"message": "Couldn't upload img",
				"data":    saveFileErr,
			})
		}
		filePath = fmt.Sprintf("uploads/testimonials/%s", file.Filename)
	}
	// End: File Upload

	testimonials := model.Testimonials{
		Img:           filePath,
		ImgAlt:        c.FormValue("img_alt"),
		ImgAltUr:      c.FormValue("img_alt_ur"),
		Name:          c.FormValue("name"),
		NameUr:        c.FormValue("name_ur"),
		Designation:   c.FormValue("designation"),
		DesignationUr: c.FormValue("designation_ur"),
		Comment:       c.FormValue("comment"),
		CommentUr:     c.FormValue("comment_ur"),
	}

	db := database.DB
	db.Create(&testimonials)
	return c.JSON(fiber.Map{"status": "success", "message": "Created Testimonials", "data": testimonials})
}

// DeleteTestimonials delete testimonials
func DeleteTestimonials(c *fiber.Ctx) error {
	id := c.Params("id")
	db := database.DB

	var testimonials model.Testimonials
	db.First(&testimonials, id)
	if testimonials.ID == 0 {
		return c.Status(404).JSON(fiber.Map{"status": "error", "message": "No Testimonials found with ID", "data": nil})

	}
	db.Delete(&testimonials)
	return c.JSON(fiber.Map{"status": "success", "message": "Gallery image successfully deleted", "data": nil})
}
