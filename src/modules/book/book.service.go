package book

import (
	"errors"

	"github.com/hilmanfjrsy/go-book/src/models"
)

type BookService interface {
	Create(book *models.Book) error
	FindAll(limit, offset int, search, categoryID string) ([]models.Book, error)
	FindByID(id string) (*models.Book, error)
	Update(id string, book *models.Book) error
	Delete(id string) error
}

type bookService struct {
	repo BookRepository
}

func NewBookService() BookService {
	return &bookService{repo: NewBookRepository()}
}

func (s *bookService) Create(book *models.Book) error {
	return s.repo.Create(book)
}

func (s *bookService) FindAll(limit, offset int, search, categoryID string) ([]models.Book, error) {
	return s.repo.FindAll(limit, offset, search, categoryID)
}

func (s *bookService) FindByID(id string) (*models.Book, error) {
	return s.repo.FindByID(id)
}

func (s *bookService) Update(id string, book *models.Book) error {
	findBook, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}
	if findBook == nil {
		return errors.New("book not found")
	}
	return s.repo.Update(id, book)
}

func (s *bookService) Delete(id string) error {
	return s.repo.Delete(id)
}
