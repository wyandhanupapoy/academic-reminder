package repository

import (
	"academic-reminder/models"
	"gorm.io/gorm"
)

type GroupRepository interface {
	Create(group *models.Group) error
	FindAll() ([]models.Group, error)
	FindByID(id uint) (*models.Group, error)
	Update(group *models.Group) error
	Delete(id uint) error
}

type groupRepository struct {
	db *gorm.DB
}

func NewGroupRepository(db *gorm.DB) GroupRepository {
	return &groupRepository{db}
}

func (r *groupRepository) Create(group *models.Group) error {
	return r.db.Create(group).Error
}

func (r *groupRepository) FindAll() ([]models.Group, error) {
	var groups []models.Group
	err := r.db.Find(&groups).Error
	return groups, err
}

func (r *groupRepository) FindByID(id uint) (*models.Group, error) {
	var group models.Group
	err := r.db.First(&group, id).Error
	if err != nil {
		return nil, err
	}
	return &group, nil
}

func (r *groupRepository) Update(group *models.Group) error {
	return r.db.Save(group).Error
}

func (r *groupRepository) Delete(id uint) error {
	return r.db.Delete(&models.Group{}, id).Error
}
