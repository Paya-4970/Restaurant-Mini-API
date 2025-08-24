package main

import (
	"log"

	"github.com/Paya-4970/API-Ecommerce/config"
	"github.com/Paya-4970/API-Ecommerce/internal/app"
	"github.com/Paya-4970/API-Ecommerce/internal/database"
	router "github.com/Paya-4970/API-Ecommerce/internal/routers"
	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.LoadConfig()
	db := database.InitDB(cfg)

	a := app.InitApp(db)
	
	
	e := gin.Default()
	router.InitRouter(e, *a)

	log.Fatal(e.Run(":" + cfg.AppPort))
}
