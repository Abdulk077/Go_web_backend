package controller

import (
	db "crud/config"
	model "crud/model"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v3"
	//	"gorm.io/gorm"
)
func CreateCashier(c fiber.Ctx) error {
	var data map[string]string
	err := c.Bind().Body(&data);
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"success": "false",
			"message": "Invalid data",
		})
	}
	if data["passcode"] == "" {
		return c.Status(400).JSON(fiber.Map{
			"success": "false",
			"message": "Passcode is required",
		})
	}
	if data["name"] == "" {
		return c.Status(400).JSON(fiber.Map{
			"success": "false",
			"message": "Name is required",
		})
	}
	cashier := model.Cashier{
		Name: data["name"],
		Password: data["Password"],
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	err = db.DB.Create(&cashier).Error
	return c.Status(200).JSON(fiber.Map{
		"success": "true",
		"message": "Cashier created successfully",
		"data": cashier,
	})
}
	//
func CashierList(c fiber.Ctx) error {
	var cashiers []model.Cashier
	limit, _ := strconv.Atoi(c.Query("limit", "10"));
	skip,_ := strconv.Atoi(c.Query("skip", "0"));
	var count int64
	db.DB.Select("*").Limit(limit).Offset(skip).Find(&cashiers).Count(&count)
	return c.Status(200).JSON(fiber.Map{
		"success": "true",
		"message": "Cashier list retrieved successfully",
		"data": cashiers,
		"count": count,
	})
}
func GetCashierDetails(c fiber.Ctx) error {
	return c.SendString("Cashier created successfully")
}
func UpdateCashier(c fiber.Ctx) error {
	return c.SendString("Cashier created successfully")
}
func DeleteCashier(c fiber.Ctx) error {
	return c.SendString("Cashier created successfully")
}