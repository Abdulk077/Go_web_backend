package controller

import (
	"github.com/gofiber/fiber/v3"
//	db7890"crud/config"
//	"gorm.io/gorm"
)

func Login(c fiber.Ctx) error {
	return c.SendString("Login successful")
}

func Logout(c fiber.Ctx) error {
	return c.SendString("Logout successful")
}

func Passcode(c fiber.Ctx) error {
	return c.Status(200).JSON(fiber.Map{
		"message": "Passcode set successfully",
	})
}