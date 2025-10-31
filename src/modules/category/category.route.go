package category

import (
	"github.com/gin-gonic/gin"
	"github.com/hilmanfjrsy/go-book/src/modules/auth"
)

func SetupRoutes(r *gin.RouterGroup, controller CategoryController) {
	category := r.Group("/categories")
	{
		category.GET("", auth.AuthMiddleware(), controller.FindAll)
		category.POST("", auth.AuthMiddleware(), controller.Create)
	}
}
