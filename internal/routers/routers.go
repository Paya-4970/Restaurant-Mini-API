package router

import (
	"github.com/Paya-4970/API-Ecommerce/internal/app"
	"github.com/gin-gonic/gin"
)

func InitRouter(r *gin.Engine, a *app.App) {
	v1 := r.Group("/v1")
	{
		v1.GET("/users", a.UserHandler.List)
		v1.GET("/user/:id", a.UserHandler.Get)
		v1.POST("/users", a.UserHandler.Create)
		v1.PUT("/user/:id", a.UserHandler.Update)
        v1.DELETE("/user/:id", a.UserHandler.Delete)
	}
	v2 := r.Group("/v2")
	{
		v2.GET("/restaurants", a.RestaurantHandler.List)
		v2.GET("/restaurant/:id", a.RestaurantHandler.Get)
		v2.PUT("restaurant/:id", a.RestaurantHandler.Update)
		v2.POST("/restaurant", a.RestaurantHandler.Create)
		v2.DELETE("/restaurant/:id", a.RestaurantHandler.Delete)
	}
	v3 := r.Group("/v3")
	{
		v3.GET("/product/:id", a.ProductHandlers.Get)
		v3.GET("/products", a.ProductHandlers.List)
		v3.POST("/product", a.ProductHandlers.Create)
		v3.PUT("product/:id", a.ProductHandlers.Update)
		v3.DELETE("product/:id", a.ProductHandlers.Delete)
	}
}
