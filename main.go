package main

import (
	"daululoom-alamgir-server/config"
	"daululoom-alamgir-server/database"
	"daululoom-alamgir-server/router"
	"log"

	rice "github.com/GeertJohan/go.rice"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/encryptcookie"
	"github.com/gofiber/fiber/v2/middleware/filesystem"
)

func main() {
	app := fiber.New(fiber.Config{
		BodyLimit: 10 * 1024 * 1024, // 10 MB File upload limit
	})
	app.Use(cors.New(cors.Config{
		AllowOrigins:     "http://localhost:3000, http://localhost:80, http://localhost",
		AllowCredentials: true,
	}))

	// Or extend your config for customization
	app.Use("/uploads", filesystem.New(filesystem.Config{
		Root: rice.MustFindBox("uploads").HTTPBox(),
	}))

	app.Use(encryptcookie.New(encryptcookie.Config{
		Key: config.Config("SECRET"),
	}))

	database.ConnectDB()
	router.SetupRoutes(app)
	log.Fatal(app.Listen(":3001"))
}
