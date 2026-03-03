package main

import (
	"crud/model"
	"fmt"
	"os"

	"github.com/gofiber/fiber/v3"
	"github.com/joho/godotenv"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB   // ✅ Global (package-level)

func main() {
	// initializing the fiber app
	app := fiber.New()
	// Load environment variables from .env file
	godotenv.Load()
	// reading the enviroment variable for database connection
//	dbhost := os.Getenv("DB_HOST")
	dbname := os.Getenv("DB_NAME")
	dbuser := os.Getenv("DB_USER")
	dbpass := os.Getenv("DB_PASSWORD")

	app.Get("/:value?", func(c fiber.Ctx) error {
		return c.Status(200).JSON(fiber.Map{
			"message": "Hello, World!",
			"value":   c.Params("value"),
		})
	})
	app.Get("/api/*", func(c fiber.Ctx) error {
		return c.Status(200).JSON(fiber.Map{
			"message": "Hello, World!",
			"value":   c.Params("value"),
		})
	})
	connection  := fmt.Sprintf("%s:%s@tcp(localhost:3306)/%s?charset=utf8mb4&parseTime=True&loc=Local",dbuser,dbpass,dbname)
	db, err := gorm.Open(mysql.Open(connection), &gorm.Config{})
	if err != nil {
		panic(err)
	}

	DB = db
	fmt.Println("Database connection established successfully!")
	app.Listen(":3000")
	AutoMigrate(db)
}

func AutoMigrate(connection *gorm.DB) {	
	connection.Debug().AutoMigrate(
		&model.Cashier{},
		&model.Category{},
		&model.Product{},
		&model.Order{},
		&model.Payment{},
		&model.PaymentType{},
		&model.Discount{},
	)
}