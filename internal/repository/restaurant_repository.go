package repository

import (
	"github.com/Paya-4970/API-Ecommerce/internal/models"
	"gorm.io/gorm"
)

type RestaurantRepository interface {
	FindByID(id uint) (*models.Restaurant, error)
	List() ([]models.Restaurant, error)
	Create(restaurant *models.Restaurant) error
	Update(restaurant *models.Restaurant) error
	Delete(id uint) error
}

type restaurantRepo struct {
	db *gorm.DB
}

func NewRestaurantRepo(db *gorm.DB) RestaurantRepository {
	return &restaurantRepo{db:db}
}

func (r *restaurantRepo) FindByID(id uint) (*models.Restaurant, error) {
	var restaurant models.Restaurant
	if err := r.db.First(&restaurant, id).Error; err != nil {
		return nil, err
	}
	return &restaurant, nil
}

func (r *restaurantRepo) List() ([]models.Restaurant, error) {
	var restaurants []models.Restaurant
	if err := r.db.Preload("Products").Find(&restaurants).Error; err != nil {
		return nil,err
	}
	return restaurants, nil
}

func (r *restaurantRepo) Create(restaurant *models.Restaurant) error {
	return r.db.Create(restaurant).Error
}

func (r *restaurantRepo) Update(restaurant *models.Restaurant) error {
	return r.db.Save(restaurant).Error
}

func (r *restaurantRepo) Delete(id uint) error {
	return r.db.Delete(&models.Restaurant{}, id).Error
}