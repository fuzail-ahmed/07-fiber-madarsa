package handler

import (
	"daululoom-alamgir-server/database"
	"daululoom-alamgir-server/model"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

// GetAllGalleryHeadings query all gallery_headings
func GetAllGalleryHeadings(c *fiber.Ctx) error {
	db := database.DB
	var gallery_headings []model.GalleryHeading
	db.Preload("GalleryImages").Find(&gallery_headings)
	return c.JSON(fiber.Map{"status": "success", "message": "All gallery_headings", "data": gallery_headings})
}

// GetAllGalleryPublic queries all gallery headings and their images
func GetAllGalleryPublic(c *fiber.Ctx) error {
	db := database.DB
	var galleryHeadings []model.GalleryHeading
	db.Preload("GalleryImages").Find(&galleryHeadings)

	lang := c.Params("lang")
	var galleryHeadingsLang []model.GalleryHeading
	for _, heading := range galleryHeadings {
		newHeading := model.GalleryHeading{
			Model:         gorm.Model{ID: heading.ID},
			Heading:       heading.Heading,
			HeadingUr:     heading.HeadingUr,
			GalleryImages: []model.GalleryImage{},
		}
		for _, img := range heading.GalleryImages {
			newImage := model.GalleryImage{
				Model:            gorm.Model{ID: img.ID},
				Img:              img.Img,
				ImgAlt:           img.ImgAlt,
				ImgAltUr:         img.ImgAltUr,
				GalleryHeadingID: img.GalleryHeadingID,
			}
			if lang == "ur" {
				newImage.ImgAlt = img.ImgAltUr
			}
			newHeading.GalleryImages = append(newHeading.GalleryImages, newImage)
		}
		galleryHeadingsLang = append(galleryHeadingsLang, newHeading)
	}

	return c.JSON(fiber.Map{"status": "success", "message": "All gallery headings", "data": galleryHeadingsLang})
}

// GetGalleryHeading query gallery_heading
func GetGalleryHeading(c *fiber.Ctx) error {
	id := c.Params("id")
	db := database.DB
	var gallery_heading model.GalleryHeading
	db.Find(&gallery_heading, id)
	if gallery_heading.ID == 0 {
		return c.Status(404).JSON(fiber.Map{"status": "error", "message": "No gallery heading found with ID", "data": nil})

	}
	return c.JSON(fiber.Map{"status": "success", "message": "GalleryHeading found", "data": gallery_heading})
}

// CreateGalleryHeading new gallery_heading
func CreateGalleryHeading(c *fiber.Ctx) error {
	gallery_heading := model.GalleryHeading{
		Heading:   c.FormValue("heading"),
		HeadingUr: c.FormValue("heading_ur"),
	}
	db := database.DB
	db.Create(&gallery_heading)
	return c.JSON(fiber.Map{"status": "success", "message": "Created gallery heading", "data": gallery_heading})
}

// DeleteGalleryHeading delete gallery_heading
func DeleteGalleryHeading(c *fiber.Ctx) error {
	id := c.Params("id")
	db := database.DB

	var gallery_heading model.GalleryHeading
	db.First(&gallery_heading, id)
	if gallery_heading.ID == 0 {
		return c.Status(404).JSON(fiber.Map{"status": "error", "message": "No gallery heading found with ID", "data": nil})

	}
	db.Delete(&gallery_heading)
	return c.JSON(fiber.Map{"status": "success", "message": "Gallery heading successfully deleted", "data": nil})
}
