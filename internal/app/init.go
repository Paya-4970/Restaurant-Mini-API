package app

import (
	"gorm.io/gorm"
	"github.com/Paya-4970/API-Ecommerce/internal/handlers"
	"github.com/Paya-4970/API-Ecommerce/internal/repository"
	"github.com/Paya-4970/API-Ecommerce/internal/services"
)

type App struct {
	UserHandler *handlers.UserHandler
	RestaurantHandler *handlers.RestaurantHandlers
	ProductHandlers *handlers.ProductsHandlers
}

func InitApp(db *gorm.DB) *App {
	// USER INIT
	uRepo := repository.NewUserRepo(db)
	uService := services.NewUserService(uRepo)
	uHanlder := handlers.NewUserHandler(uService)

	// REATAURANT INIT
	rRepo := repository.NewRestaurantRepo(db)
	rService := services.NewrestaurantService(rRepo)
	rHanlder := handlers.NewRestaurantHandlers(rService)

	// PRODUCTS INIT
	pRepo := repository.NewProductRepository(db)
	pService := services.NewProductService(pRepo)
	pHandler := handlers.NewProductsHandlers(pService) 

	return &App{
		UserHandler:uHanlder,
		RestaurantHandler: rHanlder,
		ProductHandlers: pHandler,
	}
}