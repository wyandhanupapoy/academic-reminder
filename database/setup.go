package database

import (
	"log"
	"os"
	"academic-reminder/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func ConnectDB() {
	dsn := os.Getenv("DB_URL")
	var err error

	// PERUBAHAN DI SINI: Menggunakan PreferSimpleProtocol
	// Ini wajib dilakukan jika menggunakan Supabase Connection Pooler (Port 6543)
	DB, err = gorm.Open(postgres.New(postgres.Config{
		DSN:                  dsn,
		PreferSimpleProtocol: true, // <--- Kunci penyelesaiannya di sini!
	}), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})

	if err != nil {
		log.Fatal("Gagal koneksi ke database! \n", err)
	}

	log.Println("Database terhubung!")

	DB.AutoMigrate(&models.User{}, &models.Group{}, &models.Subject{}, &models.Task{})
}