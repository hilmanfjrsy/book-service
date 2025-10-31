package category

import "github.com/hilmanfjrsy/go-book/src/models"

type CategoryService interface {
	Create(category *models.Category) error
	FindAll(limit, offset int) ([]models.Category, error)
}

type categoryService struct {
	repo CategoryRepository
}

func NewCategoryService() CategoryService {
	return &categoryService{repo: NewCategoryRepository()}
}

func (s *categoryService) Create(category *models.Category) error {
	return s.repo.Create(category)
}

func (s *categoryService) FindAll(limit, offset int) ([]models.Category, error) {
	return s.repo.FindAll(limit, offset)
}
