package routes

import (
	"github.com/gofiber/fiber/v3"

	controller "crud/controller"
)

func Setup(app *fiber.App) {
	app.Post("cashier/:cashier_id/login", controller.Login)
	app.Get("cashier/:cashier_id/logout", controller.Logout)
	app.Post("cashier/cashier_id/passcode", controller.Passcode)
//
	app.Post("/cashiers", controller.CreateCashier)
	app.Get("/cashiers", controller.CashierList)
	app.Get("/cashiers/:cashier_id", controller.GetCashierDetails)
	app.Put("/cashiers/:cashier_id", controller.UpdateCashier)
	app.Delete("/cashiers/:cashier_id", controller.DeleteCashier)

	
}