package repository

import (
	"academic-reminder/models"
	"gorm.io/gorm"
	"time"
)

type TaskRepository interface {
	Create(task *models.Task) error
	FindAllPending() ([]models.Task, error)
	FindTasksForReminder(targetTime time.Time) ([]models.Task, error)
	Update(task *models.Task) error
	Delete(id uint) error
	FindByID(id uint) (*models.Task, error)
}

type taskRepository struct {
	db *gorm.DB
}

func NewTaskRepository(db *gorm.DB) TaskRepository {
	return &taskRepository{db}
}

func (r *taskRepository) Create(task *models.Task) error {
	return r.db.Create(task).Error
}

func (r *taskRepository) FindAllPending() ([]models.Task, error) {
	var tasks []models.Task
	err := r.db.Preload("Group").Preload("Subject").Where("is_completed = ?", false).Order("deadline asc").Find(&tasks).Error
	return tasks, err
}

func (r *taskRepository) FindTasksForReminder(targetTime time.Time) ([]models.Task, error) {
	var tasks []models.Task
	err := r.db.Preload("Group").Preload("Subject").Where("is_completed = ? AND deadline <= ?", false, targetTime).Find(&tasks).Error
	return tasks, err
}

func (r *taskRepository) Update(task *models.Task) error {
	return r.db.Save(task).Error
}

func (r *taskRepository) Delete(id uint) error {
	return r.db.Delete(&models.Task{}, id).Error
}

func (r *taskRepository) FindByID(id uint) (*models.Task, error) {
	var task models.Task
	err := r.db.Preload("Group").Preload("Subject").First(&task, id).Error
	return &task, err
}
