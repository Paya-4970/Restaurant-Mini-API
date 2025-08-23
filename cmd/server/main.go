package main

import (
	"log"

	"github.com/Paya-4970/API-Ecommerce/config"
	"github.com/Paya-4970/API-Ecommerce/internal/database"
	"github.com/Paya-4970/API-Ecommerce/internal/handlers"
	"github.com/Paya-4970/API-Ecommerce/internal/repository"
	"github.com/Paya-4970/API-Ecommerce/internal/routers"
	"github.com/Paya-4970/API-Ecommerce/internal/services"
	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.LoadConfig()
	db := database.InitDB(cfg)

	e := gin.Default()

	repo := repository.NewUserRepo(db)
	service := services.NewUserService(repo)
	handler := handlers.NewUserHandler(service)

	router.InitRouter(e, *handler)

	log.Fatal(e.Run(":" + cfg.AppPort))
}
