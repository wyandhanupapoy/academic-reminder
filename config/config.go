package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

// LoadConfig memuat file .env dan melakukan validasi apakah variabel penting sudah diisi
func LoadConfig() {
	if err := godotenv.Load(); err != nil {
		log.Println("INFO: File .env tidak ditemukan, menggunakan environment OS bawaan sistem")
	}

	// Validasi Variabel Wajib (Failsafe)
	requiredEnvs := []string{"DB_URL", "JWT_SECRET", "TELEGRAM_BOT_TOKEN"}
	
	missing := false
	for _, env := range requiredEnvs {
		if os.Getenv(env) == "" {
			log.Printf("WARNING: Variabel environment wajib '%s' kosong atau tidak ditemukan!\n", env)
			missing = true
		}
	}

	if missing {
		log.Println("Saran: Harap periksa kembali file .env Anda untuk memastikan fungsionalitas aplikasi berjalan sempurna.")
	} else {
		log.Println("✅ Konfigurasi Environment berhasil dimuat dengan sempurna.")
	}
}
