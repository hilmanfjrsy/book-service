package favorite

import (
	"github.com/google/uuid"
	"github.com/hilmanfjrsy/go-book/src/models"
)

type FavoriteService interface {
	Create(userID string, favorite *models.Favorite) error
	FindAllByUserID(userID string) ([]models.Favorite, error)
}

type favoriteService struct {
	repo FavoriteRepository
}

func NewFavoriteService() FavoriteService {
	return &favoriteService{repo: NewFavoriteRepository()}
}

func (s *favoriteService) Create(userID string, favorite *models.Favorite) error {
	// Set userID from token (passed from middleware)
	var err error
	favorite.UserID, err = uuid.Parse(userID)
	if err != nil {
		return err
	}
	return s.repo.Create(favorite)
}

func (s *favoriteService) FindAllByUserID(userID string) ([]models.Favorite, error) {
	return s.repo.FindAllByUserID(userID)
}
