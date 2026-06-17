package main

import (
	"academic-reminder/config"
	"academic-reminder/database"
	"academic-reminder/models"
	"fmt"
	"golang.org/x/crypto/bcrypt"
)

func main() {
	config.LoadConfig()
	database.ConnectDB()

	// Hash password
	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)

	var admin models.User
	if err := database.DB.Where("username = ?", "admin").First(&admin).Error; err != nil {
		// Create admin user
		admin = models.User{
			Username: "admin",
			Password: string(hashedPassword),
			Role:     "admin",
		}
		database.DB.Create(&admin)
	} else {
		// Update existing password
		admin.Password = string(hashedPassword)
		database.DB.Save(&admin)
	}

	fmt.Println("Berhasil membuat akun admin! Username: admin, Password: admin123")
}
