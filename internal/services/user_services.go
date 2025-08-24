package services

import (
	"errors"

	"github.com/Paya-4970/API-Ecommerce/internal/models"
	"github.com/Paya-4970/API-Ecommerce/internal/repository"
)

type UserService interface {
	GetUser(id uint) (*models.User, error)
	ListUsers(offset, limit int) ([]models.User, error)
	CreateUser(user *models.User) error
	UpdateUser(user *models.User) error
	DeleteUser(id uint) error
}

type userService struct {
	repo repository.UserRepository
}

func NewUserService(repo repository.UserRepository) UserService {
	return &userService{repo:repo}
}

func (u *userService) GetUser(id uint) (*models.User, error) {
	return u.repo.FindByID(id)
}

func (u *userService) ListUsers(offset, limit int) ([]models.User, error) {
	return u.repo.List(offset, limit)
}

func (s *userService) CreateUser(user *models.User) error {
	existing, _ := s.repo.List(0, 100) 
	for _, u := range existing {
		if u.Email == user.Email {
			return errors.New("email already exists")
		}
	}
	return s.repo.Create(user)
}

func (s *userService) UpdateUser(user *models.User) error {
	return s.repo.Update(user)
}

func (s *userService) DeleteUser(id uint) error {
	return s.repo.Delete(id)
}