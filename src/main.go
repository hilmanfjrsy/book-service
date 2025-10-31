package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/hilmanfjrsy/go-book/src/config"
	"github.com/hilmanfjrsy/go-book/src/migration"
	"github.com/hilmanfjrsy/go-book/src/modules/auth"
	"github.com/hilmanfjrsy/go-book/src/modules/book"
	"github.com/hilmanfjrsy/go-book/src/modules/category"
	"github.com/hilmanfjrsy/go-book/src/modules/favorite"

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "github.com/hilmanfjrsy/go-book/docs"
)

// @title           Go Book API
// @version         1.0
// @description     This is a REST API for managing books with authentication
// @termsOfService  http://swagger.io/terms/

// @contact.name   API Support
// @contact.email  support@example.com

// @license.name  Apache 2.0
// @license.url   http://www.apache.org/licenses/LICENSE-2.0.html

// @host      localhost:8080
// @BasePath  /api

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.
func main() {
	config.LoadEnv()
	config.ConnectDB()
	migration.Migrate()

	r := gin.Default()

	api := r.Group("/api")
	auth.SetupRoutes(api, auth.NewAuthController())
	book.SetupRoutes(api, book.NewBookController())
	category.SetupRoutes(api, category.NewCategoryController())
	favorite.SetupRoutes(api, favorite.NewFavoriteController())

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	port := config.Env.Port
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatal(err)
	}
}
