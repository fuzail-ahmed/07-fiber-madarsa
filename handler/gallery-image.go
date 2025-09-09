package handler

import (
	"daululoom-alamgir-server/database"
	"daululoom-alamgir-server/model"
	"fmt"
	"log"
	"mime/multipart"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"
)

// GetAllGalleryImages query all gallery_images
func GetAllGalleryImages(c *fiber.Ctx) error {
	db := database.DB
	var gallery_images []model.GalleryImage
	db.Find(&gallery_images)
	return c.JSON(fiber.Map{"status": "success", "message": "All gallery_images", "data": gallery_images})
}

type GalleryImageNew struct {
	Img              *multipart.FileHeader
	Alt              string
	ImgAltUr         string
	ImgIndex         string
	GalleryHeadingID uint
}

// GetGalleryImage query gallery_image
func GetGalleryImage(c *fiber.Ctx) error {
	id := c.Params("id")
	db := database.DB
	var gallery_image model.GalleryImage
	db.Find(&gallery_image, id)
	if gallery_image.ID == 0 {
		return c.Status(404).JSON(fiber.Map{"status": "error", "message": "No gallery image found with ID", "data": nil})

	}
	return c.JSON(fiber.Map{"status": "success", "message": "GalleryImage found", "data": gallery_image})
}

func GetKeyByUnderscore(str string) string {
	index := strings.LastIndex(str, "_")
	return str[index+1:]
}

// CreateGalleryImage new gallery_image
func CreateGalleryImage(c *fiber.Ctx) error {
	// TODO: Validation

	// File upload
	filePath := ""
	form, fErr := c.MultipartForm()
	if fErr != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Couldn't upload img",
			"data":    fErr.Error(),
		})
	}

	var galleryImages []GalleryImageNew

	log.Println(filePath)
	for formFieldName, fileHeaders := range form.File {
		for _, fileHeader := range fileHeaders {
			log.Println(`formFieldName: `, formFieldName)
			log.Println(`fileHeaders: `, fileHeader)
			GalleryIdx := GetKeyByUnderscore(formFieldName)

			galleryImages = append(galleryImages, GalleryImageNew{Img: fileHeader, ImgIndex: GalleryIdx, Alt: "", ImgAltUr: ""})
		}
	}

	for valFieldName, valHeaders := range form.Value {
		log.Println(`valFieldName: `, valFieldName, ` valHeaders: `, valHeaders)

		indexStr := GetKeyByUnderscore(valFieldName)
		for galleryImageIdx, galleryImage := range galleryImages {
			log.Println(`galleryImage.ImgIndex: `, galleryImage.ImgIndex)
			log.Println(`indexStr: `, indexStr, "img_alt_"+indexStr, "img_alt_ur_"+indexStr)

			if galleryImage.ImgIndex == indexStr {

				if valFieldName == "img_alt_"+indexStr {
					galleryImages[galleryImageIdx].Alt = valHeaders[0]
				}

				if valFieldName == "img_alt_ur_"+indexStr {
					galleryImages[galleryImageIdx].ImgAltUr = valHeaders[0]
				}

			} else {
				if valFieldName == "gallery_heading_id" {
					ghID64, _ := strconv.ParseUint(valHeaders[0], 10, 32)
					galleryImages[galleryImageIdx].GalleryHeadingID = uint(ghID64)
				}
			}
		}
	}

	log.Printf("%v+\n", galleryImages)

	var galleryImagesDB []model.GalleryImage
	for _, file := range galleryImages {
		filePath = ""
		saveFileErr := c.SaveFile(file.Img, fmt.Sprintf("uploads/gallery-image/%s", file.Img.Filename))
		if saveFileErr != nil {
			log.Println(saveFileErr.Error())
		}
		filePath = fmt.Sprintf("uploads/gallery-image/%s", file.Img.Filename)

		galleryImagesDB = append(galleryImagesDB, model.GalleryImage{
			Img:              filePath,
			ImgAlt:           file.Alt,
			ImgAltUr:         file.ImgAltUr,
			GalleryHeadingID: file.GalleryHeadingID,
		})
	}
	// End: File Upload

	db := database.DB
	db.Create(&galleryImagesDB)
	return c.JSON(fiber.Map{"status": "success", "message": "Created gallery image", "data": galleryImagesDB})
}

// DeleteGalleryImage delete gallery_image
func DeleteGalleryImage(c *fiber.Ctx) error {
	id := c.Params("id")
	db := database.DB

	var gallery_image model.GalleryImage
	db.First(&gallery_image, id)
	if gallery_image.ID == 0 {
		return c.Status(404).JSON(fiber.Map{"status": "error", "message": "No gallery image found with ID", "data": nil})

	}
	db.Delete(&gallery_image)
	return c.JSON(fiber.Map{"status": "success", "message": "Gallery image successfully deleted", "data": nil})
}
