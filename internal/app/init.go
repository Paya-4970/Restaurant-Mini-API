package app

import (
	"gorm.io/gorm"
	"github.com/Paya-4970/API-Ecommerce/internal/handlers"
	"github.com/Paya-4970/API-Ecommerce/internal/repository"
	"github.com/Paya-4970/API-Ecommerce/internal/services"
)

type App struct {
	UserHandler *handlers.UserHandler
}

func InitApp(db *gorm.DB) *App {
	uRepo := repository.NewUserRepo(db)
	uService := services.NewUserService(uRepo)
	uHanlder := handlers.NewUserHandler(uService)

	return &App{
		UserHandler:uHanlder,
	}
}