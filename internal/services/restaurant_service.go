package services

import (
	_"fmt"

	"github.com/Paya-4970/API-Ecommerce/internal/models"
	"github.com/Paya-4970/API-Ecommerce/internal/repository"
)

type RestaurantService interface {
	GetRestaurant(id uint) (*models.Restaurant, error)
	ListRestaurant() ([]models.Restaurant, error)
	CreateRestaurant(restaurant *models.Restaurant) error
	UpdateRestaurant(restaurant *models.Restaurant) error
	DeleteRestaurant(id uint) error
}

type restaurantService struct{
	repo repository.RestaurantRepository
}

func NewrestaurantService (repo repository.RestaurantRepository) RestaurantService {
	return &restaurantService{repo:repo}
}

func (r *restaurantService) GetRestaurant(id uint) (*models.Restaurant, error) {
	return r.repo.FindByID(id)
}

func (r *restaurantService) ListRestaurant() ([]models.Restaurant, error) {
	return r.repo.List()
}

func (r *restaurantService) CreateRestaurant(restaurant *models.Restaurant) error {
	return r.repo.Create(restaurant)
}

func (r *restaurantService) UpdateRestaurant(restaurant *models.Restaurant) error {
	return r.repo.Update(restaurant)
}

func (r *restaurantService) DeleteRestaurant(id uint) error {
	return r.repo.Delete(id)
}