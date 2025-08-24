package handlers

import (
	"net/http"
	"strconv"

	"github.com/Paya-4970/API-Ecommerce/internal/models"
	"github.com/Paya-4970/API-Ecommerce/internal/services"
	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	service services.UserService
}

func NewUserHandler(s services.UserService) *UserHandler {
	return &UserHandler{service: s}
}

func (h *UserHandler) List(g *gin.Context) {
	offset, _ := strconv.Atoi(g.DefaultQuery("offset", "0"))
	limit, _ := strconv.Atoi(g.DefaultQuery("limit", "20"))
	users, err := h.service.ListUsers(offset, limit)
	if err != nil {
		g.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	g.JSON(200, users)
}

func (h *UserHandler) Get(g *gin.Context) {
	id := g.Param("id")
	num, err := strconv.Atoi(id)

	if err != nil || num <= 0 {
		g.JSON(http.StatusBadRequest, gin.H{"error": "id can not 0 or less"})
		return
	}

	user, err := h.service.GetUser(uint(num))
	if err != nil {
		g.JSON(http.StatusBadRequest, gin.H{"user": "user not found"})
	}
	g.JSON(200, user)
}

func (h *UserHandler) Create(c *gin.Context) {
	var user models.User
	err := c.ShouldBindJSON(&user)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error":err.Error()})
		return
	}
	if err := h.service.CreateUser(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error":err.Error()})
		return
	}
	c.JSON(http.StatusCreated, user)
}

func (h *UserHandler) Update(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	var user models.User
	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error":err.Error()})
		return
	}
	user.ID = uint(id)
	if err := h.service.UpdateUser(&user); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, user)
}

func (h *UserHandler) Delete(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error":"invalid id"})
		return
	}
	if err := h.service.DeleteUser(uint(id)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error":err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}