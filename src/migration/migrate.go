package migration

import (
	"log"

	"github.com/hilmanfjrsy/go-book/src/config"
	"github.com/hilmanfjrsy/go-book/src/models"
)

func Migrate() {
	config.DB.AutoMigrate(
		&models.User{},
		&models.Category{},
		&models.Book{},
		&models.Favorite{},
	)
	log.Println("Database migrated successfully")
}
