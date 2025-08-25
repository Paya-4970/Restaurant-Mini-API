package handlers

import (
	"net/http"
	"strconv"

	"github.com/Paya-4970/API-Ecommerce/internal/services"
	"github.com/gin-gonic/gin"
)

type RestaurantHandlers struct {
	service services.RestaurantService
}

func NewRestaurantHandlers(s services.RestaurantService) *RestaurantHandlers {
	return &RestaurantHandlers{service:s}
}

func (r *RestaurantHandlers) Get(c *gin.Context) {
	id :=  c.Param("id")
	num, err := strconv.Atoi(id)
	if err != nil || num <= 0{
		c.JSON(http.StatusBadRequest, gin.H{"error":"invalid id"})
		return
	}
	user, err := r.service.GetRestaurant(uint(num))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error":err.Error()})
		return
	}
	c.JSON(200, user)
}

func (r *RestaurantHandlers) List(c *gin.Context) {
	restaurants, err := r.service.ListRestaurant()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error":err.Error()})
		return
	}
	c.JSON(200, restaurants)
}
