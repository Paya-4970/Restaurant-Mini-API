package router

import (
	"github.com/Paya-4970/API-Ecommerce/internal/handlers"
	"github.com/gin-gonic/gin"
)

func InitRouter(r *gin.Engine, uh handlers.UserHandler) {
    v1 := r.Group("/v1")
    {
        v1.GET("/users", uh.List)
    }
}
