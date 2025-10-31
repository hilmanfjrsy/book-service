package auth

import "github.com/gin-gonic/gin"

func SetupRoutes(r *gin.RouterGroup, controller AuthController) {
	auth := r.Group("/auth")
	{
		auth.POST("/register", controller.Register)
		auth.POST("/login", controller.Login)
	}
}
