package favorite

import (
	"github.com/google/uuid"
	"github.com/hilmanfjrsy/go-book/src/config"
	"github.com/hilmanfjrsy/go-book/src/models"
	"gorm.io/gorm"
)

type FavoriteRepository interface {
	Create(favorite *models.Favorite) error
	FindAllByUserID(userID string) ([]models.Favorite, error)
}

type favoriteRepository struct {
	db *gorm.DB
}

func NewFavoriteRepository() FavoriteRepository {
	return &favoriteRepository{db: config.DB}
}

func (r *favoriteRepository) Create(favorite *models.Favorite) error {
	return r.db.Create(favorite).Error
}

func (r *favoriteRepository) FindAllByUserID(userID string) ([]models.Favorite, error) {
	var favorites []models.Favorite
	uuid, err := uuid.Parse(userID)
	if err != nil {
		return nil, err
	}
	err = r.db.Where("user_id = ?", uuid).Preload("Book").Find(&favorites).Error
	return favorites, err
}
