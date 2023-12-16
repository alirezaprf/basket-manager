package db

import (
	"os"
	"fmt"
	"shoplist/models"

	"golang.org/x/crypto/bcrypt"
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

	if err := db.AutoMigrate(&models.User{}); err != nil {
		panic("User Migration Failed")
	}

	if err := db.AutoMigrate(&models.Basket{}); err != nil {
		fmt.Println("Basket Migration Failed")
		panic(err.Error())
	}
}
func CrateUser(u *models.User) error {
	result := db.Create(u)
	return result.Error
}
func ValidateUser(username, password string, user *models.User) (bool, error) {
	// Retrieve the user by username
	result := db.Where("username = ?", username).First(user)
	if result.Error != nil {
		// Handle error (user not found or other issues)
		return false, result.Error
	}

	// Compare the hashed password with the input password
	err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		// Passwords do not match
		return false, nil
	}

	// Valid username and password
	return true, nil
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
