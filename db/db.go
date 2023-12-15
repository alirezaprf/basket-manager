package db

import (
	"os"
	"fmt"
	"shoplist/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	glogger "gorm.io/gorm/logger"
)

var dsn = os.Getenv("BASKET_DATABASE_URL")
var db *gorm.DB
var db_err error

func Init() {
	db, db_err = gorm.Open(postgres.Open(dsn), &gorm.Config{

		Logger: glogger.Default.LogMode(glogger.Silent),
	})
	if db_err != nil {
		panic("failed to connect database")
	}
	fmt.Println("DB Connected Succesfuly")

	if err := db.AutoMigrate(&models.Basket{}); err != nil {
		fmt.Println("Migration Failed")
	}
}

func CreateBasket(b *models.Basket) error {
	result := db.Create(b)
	return result.Error
}

func GetBaskets() ([]models.Basket, error) {
	baskets := []models.Basket{}
	result := db.Find(&baskets)
	return baskets, result.Error
}
func Getbasket(b *models.Basket) error {
	result := db.First(b)
	return result.Error
}

func DeleteBasket(b *models.Basket) (bool, error) {
	result := db.Delete(b)
	return result.RowsAffected > 0, result.Error

}
func UpdateBasket(b *models.Basket, values any) (bool, error) {
	result := db.Model(b).Where("state = ?", false).Updates(values)
	return result.RowsAffected > 0, result.Error
}
