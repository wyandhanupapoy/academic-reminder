package service

import (
	"academic-reminder/models"
	"academic-reminder/repository"
)

type GroupService interface {
	CreateGroup(group *models.Group) error
	GetAllGroups() ([]models.Group, error)
	GetGroupByID(id uint) (*models.Group, error)
	UpdateGroup(group *models.Group) error
	DeleteGroup(id uint) error
}

type groupService struct {
	repo repository.GroupRepository
}

func NewGroupService(repo repository.GroupRepository) GroupService {
	return &groupService{repo}
}

func (s *groupService) CreateGroup(group *models.Group) error {
	return s.repo.Create(group)
}

func (s *groupService) GetAllGroups() ([]models.Group, error) {
	return s.repo.FindAll()
}

func (s *groupService) GetGroupByID(id uint) (*models.Group, error) {
	return s.repo.FindByID(id)
}

func (s *groupService) UpdateGroup(group *models.Group) error {
	return s.repo.Update(group)
}

func (s *groupService) DeleteGroup(id uint) error {
	return s.repo.Delete(id)
}
