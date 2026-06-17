package service

import (
	"academic-reminder/models"
	"academic-reminder/repository"
)

type TaskService interface {
	CreateTask(task *models.Task) error
	GetPendingTasks() ([]models.Task, error)
	GetTaskByID(id uint) (*models.Task, error)
	UpdateTask(task *models.Task) error
	DeleteTask(id uint) error
	CompleteTask(id uint) error
}

type taskService struct {
	repo repository.TaskRepository
}

func NewTaskService(repo repository.TaskRepository) TaskService {
	return &taskService{repo}
}

func (s *taskService) CreateTask(task *models.Task) error {
	return s.repo.Create(task)
}

func (s *taskService) GetPendingTasks() ([]models.Task, error) {
	return s.repo.FindAllPending()
}

func (s *taskService) GetTaskByID(id uint) (*models.Task, error) {
	return s.repo.FindByID(id)
}

func (s *taskService) UpdateTask(task *models.Task) error {
	return s.repo.Update(task)
}

func (s *taskService) DeleteTask(id uint) error {
	return s.repo.Delete(id)
}

func (s *taskService) CompleteTask(id uint) error {
	task, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}

	task.IsCompleted = true
	if err := s.repo.Update(task); err != nil {
		return err
	}

	// Kloning jika berulang
	if task.Recurrence != "none" {
		newTask := &models.Task{
			Title:         task.Title,
			Description:   task.Description,
			GroupID:       task.GroupID,
			SubjectID:     task.SubjectID,
			Recurrence:    task.Recurrence,
			ReminderLevel: 0,
			IsCompleted:   false,
		}

		if task.Recurrence == "daily" {
			newTask.Deadline = task.Deadline.AddDate(0, 0, 1)
		} else if task.Recurrence == "weekly" {
			newTask.Deadline = task.Deadline.AddDate(0, 0, 7)
		} else if task.Recurrence == "monthly" {
			newTask.Deadline = task.Deadline.AddDate(0, 1, 0)
		}

		return s.repo.Create(newTask)
	}

	return nil
}
