package worker

import (
	"academic-reminder/bot"
	"academic-reminder/database"
	"academic-reminder/models"
	"fmt"
	"log"
	"strconv"
	"time"

	"github.com/robfig/cron/v3"
	"gopkg.in/telebot.v3"
)

func StartCron() {
	c := cron.New()
	c.AddFunc("* * * * *", processReminders)
	c.Start()
	log.Println("Cron job scheduler berjalan...")
}

func processReminders() {
	// Level 1: H-7
	// Level 2: H-3
	// Level 3: H-1
	// Level 4: 1 Hour before
	
	now := time.Now()
	
	// Start a transaction
	tx := database.DB.Begin()
	if tx.Error != nil {
		return
	}
	defer tx.Rollback()

	var tasks []models.Task
	
	// Gunakan FOR UPDATE SKIP LOCKED agar race-safe jika worker berjalan > 1 instance
	// Cari tugas yang deadline-nya < 24 jam dan belum dikirim notif level 3
	err := tx.Raw(`
		SELECT * FROM tasks 
		WHERE is_completed = false 
		AND reminder_level < 3 
		AND deadline <= ? 
		FOR UPDATE SKIP LOCKED
	`, now.Add(24*time.Hour)).Scan(&tasks).Error

	if err != nil {
		log.Println("Error fetching tasks for cron:", err)
		return
	}

	for _, task := range tasks {
		// Fetch relations (Raw query tidak otomatis preload)
		var group models.Group
		tx.First(&group, task.GroupID)
		var subject models.Subject
		tx.First(&subject, task.SubjectID)
		
		task.Group = group
		task.Subject = subject

		sendTelegramMessage(task)
		
		// Update reminder level to 3 (meaning H-1 sent)
		tx.Model(&models.Task{}).Where("id = ?", task.ID).Update("reminder_level", 3)
	}

	tx.Commit()
}

func sendTelegramMessage(task models.Task) {
	if bot.Bot == nil {
		log.Println("Telegram bot is not initialized. Gunakan HTTP/API biasa jika telebot tidak aktif.")
		return
	}

	chatIDInt, err := strconv.ParseInt(task.Group.ChatID, 10, 64)
	if err != nil {
		log.Printf("Invalid chat ID format for group %s\n", task.Group.Name)
		return
	}
	chatID := telebot.ChatID(chatIDInt)

	messageText := fmt.Sprintf("🚨 *PENGINGAT AKADEMIK %s* 🚨\n\n*Mata Kuliah:* %s\n*Tugas:* %s\n*Detail:* %s\n*Deadline:* %s",
		task.Group.Name, task.Subject.Name, task.Title, task.Description, task.Deadline.Format("02 Jan 2006 15:04"))

	_, err = bot.Bot.Send(chatID, messageText, telebot.ModeMarkdown)
	if err != nil {
		log.Printf("Gagal mengirim notifikasi ke Telegram: %v\n", err)
	} else {
		log.Printf("✅ Notifikasi Telegram '%s' berhasil dikirim ke grup %s\n", task.Title, task.Group.Name)
	}
}