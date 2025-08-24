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
		v2.GET("/restaurant/:id", a.RestaurantHandler.Get)
	}
}
