package favorite

import (
	"github.com/gin-gonic/gin"
	"github.com/hilmanfjrsy/go-book/src/modules/auth"
)

func SetupRoutes(r *gin.RouterGroup, controller FavoriteController) {
	favorite := r.Group("/favorites")
	{
		favorite.GET("", auth.AuthMiddleware(), controller.FindAll)
		favorite.POST("", auth.AuthMiddleware(), controller.Create)
	}
}
