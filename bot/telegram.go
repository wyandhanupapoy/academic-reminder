package bot

import (
	"academic-reminder/database"
	"academic-reminder/models"
	"fmt"
	"log"
	"os"
	"time"

	"gopkg.in/telebot.v3"
)

var Bot *telebot.Bot

func InitBot() {
	token := os.Getenv("TELEGRAM_BOT_TOKEN")
	if token == "" {
		log.Println("TELEGRAM_BOT_TOKEN is missing. Bot interaktif dinonaktifkan.")
		return
	}

	pref := telebot.Settings{
		Token:  token,
		Poller: &telebot.LongPoller{Timeout: 10 * time.Second},
	}

	var err error
	Bot, err = telebot.NewBot(pref)
	if err != nil {
		log.Fatal("Failed to initialize telegram bot:", err)
		return
	}

	// Setup commands
	Bot.Handle("/tugas", handleGetTugas)
	Bot.Handle("/set_kalender", handleSetKalender) // Command baru untuk mempermudah user
	Bot.Handle("/help", handleHelp)
	
	go Bot.Start()
	log.Println("Telegram Bot (Interactive) started...")
}

func handleHelp(c telebot.Context) error {
	helpText := `🤖 *Panduan Penggunaan Academic Reminder Bot* 🤖

Berikut adalah daftar perintah yang bisa Anda gunakan:

1️⃣ /tugas
Melihat daftar tugas/agenda yang belum selesai untuk grup ini.

2️⃣ /set\_kalender
Menautkan grup/chat ini ke saluran "Kalender Pusat" agar bisa menerima pengingat jadwal akademik resmi.

3️⃣ /help
Menampilkan pesan panduan ini.`
	
	return c.Send(helpText, telebot.ModeMarkdown)
}

func handleGetTugas(c telebot.Context) error {
	chatID := fmt.Sprintf("%d", c.Chat().ID)
	
	// Cek apakah chatID ini terdaftar di setidaknya satu grup
	var count int64
	database.DB.Model(&models.Group{}).Where("chat_id = ?", chatID).Count(&count)
	if count == 0 {
		log.Printf("INFO: Grup tidak dikenal mencoba menggunakan bot. Chat ID: %s", chatID)
		return c.Send(fmt.Sprintf("Grup/Chat ini belum terdaftar di sistem Academic Reminder. Daftarkan Chat ID ini di admin dashboard: %s", chatID))
	}

	// Find pending tasks for any group associated with this chatID
	var tasks []models.Task
	database.DB.Joins("JOIN groups ON groups.id = tasks.group_id").
		Preload("Subject").
		Where("groups.chat_id = ? AND tasks.is_completed = false AND tasks.deadline > ?", chatID, time.Now()).
		Order("tasks.deadline ASC").
		Find(&tasks)

	if len(tasks) == 0 {
		return c.Send("🎉 Hore! Tidak ada tugas yang belum selesai untuk grup ini.")
	}

	message := "📚 *Daftar Agenda/Tugas Belum Selesai:*\n\n"
	for i, task := range tasks {
		message += fmt.Sprintf("%d. *%s* (%s)\n   Deadline: %s\n", i+1, task.Title, task.Subject.Name, task.Deadline.Format("02 Jan 2006 15:04"))
	}

	return c.Send(message, telebot.ModeMarkdown)
}

func handleSetKalender(c telebot.Context) error {
	chatID := fmt.Sprintf("%d", c.Chat().ID)
	
	// Cari grup "Kalender Pusat"
	var group models.Group
	if err := database.DB.Where("name = ?", "Kalender Pusat").First(&group).Error; err != nil {
		return c.Send("Grup 'Kalender Pusat' belum dibuat di database. Jalankan seeder terlebih dahulu.")
	}

	// Update Chat ID
	database.DB.Model(&group).Update("chat_id", chatID)
	
	return c.Send("✅ Mantap! Grup ini sekarang telah ditautkan sebagai penerima notifikasi *Kalender Pusat*. Ketik /tugas untuk melihat jadwal.", telebot.ModeMarkdown)
}
