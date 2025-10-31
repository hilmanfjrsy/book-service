package book

import (
	"github.com/hilmanfjrsy/go-book/src/config"
	"github.com/hilmanfjrsy/go-book/src/models"
	"gorm.io/gorm"
)

type BookRepository interface {
	Create(book *models.Book) error
	FindAll(limit, offset int, search, categoryID string) ([]models.Book, error)
	FindByID(id string) (*models.Book, error)
	Update(id string, book *models.Book) error
	Delete(id string) error
}

type bookRepository struct {
	db *gorm.DB
}

func NewBookRepository() BookRepository {
	return &bookRepository{db: config.DB}
}

func (r *bookRepository) Create(book *models.Book) error {
	return r.db.Create(book).Error
}

func (r *bookRepository) FindAll(limit, offset int, search, categoryID string) ([]models.Book, error) {
	var books []models.Book
	if limit == 0 {
		limit = 10
	}
	tx := r.db.Limit(limit).Offset(offset)
	if search != "" {
		tx = tx.Where("title ILIKE ? OR author ILIKE ?", "%"+search+"%", "%"+search+"%")
	}
	if categoryID != "" {
		tx = tx.Where("category_id = ?", categoryID)
	}
	err := tx.Find(&books).Error
	return books, err
}

func (r *bookRepository) FindByID(id string) (*models.Book, error) {
	var book models.Book
	err := r.db.Where("id = ?", id).First(&book).Error
	return &book, err
}

func (r *bookRepository) Update(id string, book *models.Book) error {
	return r.db.Where("id = ?", id).Save(book).Error
}

func (r *bookRepository) Delete(id string) error {
	return r.db.Where("id = ?", id).Delete(&models.Book{}).Error
}
