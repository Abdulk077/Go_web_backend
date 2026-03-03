package config

import (
	"crud/model"
	"fmt"
	"os"

	"github.com/joho/godotenv"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)
var DB *gorm.DB   // ✅ Global (package-level)

func Connect(){
		// Load environment variables from .env file
	godotenv.Load()
	// reading the enviroment variable for database connection
//	dbhost := os.Getenv("DB_HOST")
	dbname := os.Getenv("DB_NAME")
	dbuser := os.Getenv("DB_USER")
	dbpass := os.Getenv("DB_PASSWORD")

	connection  := fmt.Sprintf("%s:%s@tcp(localhost:3306)/%s?charset=utf8mb4&parseTime=True&loc=Local",dbuser,dbpass,dbname)
	db, err := gorm.Open(mysql.Open(connection), &gorm.Config{})
	if err != nil {
		panic(err)
	}

	DB = db
	fmt.Println("Database connection established successfully!")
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