package main

import (
	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
	"os"
	"github.com/joho/godotenv"
	"time"
)
var DB *gorm.DB
func main() {
    app := fiber.New()
	
    app.Get("/:value?", func(c fiber.Ctx) error {
        return c.Status(200).JSON(fiber.Map{
			"message": "Hello, World!",
			"value": c.Params("value"),
		})
    })
	app.Get("/api/*", func(c fiber.Ctx) error {
        return c.Status(200).JSON(fiber.Map{
			"message": "Hello, World!",
			"value": c.Params("value"),
		})
    })


    app.Listen(":3000")
}