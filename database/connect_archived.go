package database

// import (
// 	"context"
// 	"daululoom-alamgir-server/model"
// 	"fmt"
// 	"log"

// 	"github.com/spf13/viper" // Using viper for environment variables
// 	"gorm.io/driver/postgres"
// 	"gorm.io/gorm"
// )

// type Config struct {
// 	Host     string `mapstructure:"DB_HOST"`
// 	Port     uint16 `mapstructure:"DB_PORT"`
// 	User     string `mapstructure:"DB_USER"`
// 	Password string `mapstructure:"DB_PASSWORD"`
// 	Name     string `mapstructure:"DB_NAME"`
// }

// func Init() {
// 	viper.SetConfigType("env")  // Assuming environment variables are in .env file
// 	err := viper.ReadInConfig() // Read environment variables
// 	if err != nil {
// 		log.Fatal("Error reading environment variables:", err)
// 	}

// 	var config Config
// 	err = viper.Unmarshal(&config) // Unmarshal into Config struct
// 	if err != nil {
// 		log.Fatal("Error unmarshalling environment variables:", err)
// 	}

// 	ctx := context.Background() // Use context.Background() or a custom context with timeout
// 	err = ConnectDB(ctx, config)
// 	if err != nil {
// 		log.Fatal("Error connecting to database:", err)
// 	}

// 	err = MigrateDB(ctx)
// 	if err != nil {
// 		log.Fatal("Error in migration:", err)
// 	}
// }

// func ConnectDB(ctx context.Context, config Config) error {
// 	dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
// 		config.Host, config.Port, config.User, config.Password, config.Name)

// 	DB, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
// 	if err != nil {
// 		return err // Return error for handling
// 	}

// 	log.Println("Connection Opened to Database")

// 	return nil
// }

// func MigrateDB(ctx context.Context) error {
// 	if err := DB.WithContext(ctx).AutoMigrate(
// 		&model.User{},
// 		&model.Event{},
// 		&model.EventImage{},
// 		&model.FacultyMember{},
// 		&model.GalleryHeading{},
// 		&model.GalleryImage{},
// 		&model.Testimonials{},
// 	); err != nil {
// 		return err // Return original error
// 	}

// 	log.Println("Database Migrated")

// 	return nil
// }
