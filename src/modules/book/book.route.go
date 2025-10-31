package book

import (
	"github.com/gin-gonic/gin"
	"github.com/hilmanfjrsy/go-book/src/modules/auth"
)

func SetupRoutes(r *gin.RouterGroup, controller BookController) {
	book := r.Group("/books")
	{
		book.GET("", controller.FindAll)
		book.GET("/:id", controller.FindByID)
		book.POST("", auth.AuthMiddleware(), controller.Create)
		book.PUT("/:id", auth.AuthMiddleware(), controller.Update)
		book.DELETE("/:id", auth.AuthMiddleware(), controller.Delete)
	}
}
