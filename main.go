package main

import (
	"academic-reminder/bot"
	"academic-reminder/config"
	"academic-reminder/database"
	"academic-reminder/handlers"
	"academic-reminder/middleware"
	"academic-reminder/repository"
	"academic-reminder/service"
	"academic-reminder/worker"
	"log"
	"os"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

func main() {
	// 1. Load Konfigurasi & Environment
	config.LoadConfig()

	// 2. Init Database
	database.ConnectDB()

	// Init Validator
	v := validator.New()

	// Init Repositories
	userRepo := repository.NewUserRepository(database.DB)
	groupRepo := repository.NewGroupRepository(database.DB)
	subjectRepo := repository.NewSubjectRepository(database.DB)
	taskRepo := repository.NewTaskRepository(database.DB)

	// Init Services
	authService := service.NewAuthService(userRepo)
	groupService := service.NewGroupService(groupRepo)
	subjectService := service.NewSubjectService(subjectRepo)
	taskService := service.NewTaskService(taskRepo)

	// Init Handlers
	authHandler := handlers.NewAuthHandler(authService, v)
	groupHandler := handlers.NewGroupHandler(groupService, v)
	subjectHandler := handlers.NewSubjectHandler(subjectService, v)
	taskHandler := handlers.NewTaskHandler(taskService, v)

	// Init Telegram Bot
	bot.InitBot()

	// Init Worker (Cron)
	worker.StartCron()

	// Init Fiber App
	app := fiber.New()
	app.Use(logger.New())
	app.Use(recover.New())
	app.Use(cors.New())

	// Serve Frontend (Admin Dashboard)
	app.Static("/", "./public")

	// Routes
	api := app.Group("/api/v1")

	// Public routes
	api.Post("/login", authHandler.Login)
	api.Post("/register", authHandler.Register)

	// Protected routes
	protected := api.Group("/", middleware.Protected())

	protected.Post("/groups", groupHandler.CreateGroup)
	protected.Get("/groups", groupHandler.GetAllGroups)
	protected.Put("/groups/:id", groupHandler.UpdateGroup)
	protected.Delete("/groups/:id", groupHandler.DeleteGroup)

	protected.Post("/subjects", subjectHandler.CreateSubject)
	protected.Get("/subjects", subjectHandler.GetAllSubjects)
	protected.Put("/subjects/:id", subjectHandler.UpdateSubject)
	protected.Delete("/subjects/:id", subjectHandler.DeleteSubject)

	protected.Post("/tasks", taskHandler.CreateTask)
	protected.Get("/tasks", taskHandler.GetPendingTasks)
	protected.Put("/tasks/:id", taskHandler.UpdateTask)
	protected.Delete("/tasks/:id", taskHandler.DeleteTask)
	protected.Post("/tasks/:id/complete", taskHandler.CompleteTask)

	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}
	
	log.Printf("Server berjalan di port %s", port)
	app.Listen(":" + port)
}