package main

import (
	"fmt"
	db "crud/config"
	"github.com/gofiber/fiber/v3"
	routes "crud/routes"
	//"github.com/joho/godotenv"
	//"gorm.io/driver/mysql"
	//"gorm.io/gorm"
)


func main() {
	// initializing the fiber app
	app := fiber.New()
	//app.Use(app)
	routes.Setup(app)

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
	db.Connect()
	fmt.Println("Auto migration takes palce successfully")	
	app.Listen(":8080")

}

