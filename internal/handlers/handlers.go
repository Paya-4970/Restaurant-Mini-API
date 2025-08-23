package handlers

import (
	"net/http"
	"strconv"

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