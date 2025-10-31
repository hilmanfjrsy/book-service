package book

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/hilmanfjrsy/go-book/src/models"
)

type BookController interface {
	Create(c *gin.Context)
	FindAll(c *gin.Context)
	FindByID(c *gin.Context)
	Update(c *gin.Context)
	Delete(c *gin.Context)
}

type bookController struct {
	service BookService
}

type CreateBookRequest struct {
	Title      string `json:"title" binding:"required"`
	Author     string `json:"author" binding:"required"`
	Publisher  string `json:"publisher" binding:"required"`
	Year       int    `json:"year" binding:"required"`
	CategoryID string `json:"category_id" binding:"required"`
}

type UpdateBookRequest struct {
	Title      string `json:"title"`
	Author     string `json:"author"`
	Publisher  string `json:"publisher"`
	Year       int    `json:"year"`
	CategoryID string `json:"category_id"`
}

func NewBookController() BookController {
	return &bookController{service: NewBookService()}
}

// Create godoc
// @Summary      Create a new book
// @Description  Create a new book entry (requires authentication)
// @Tags         books
// @Accept       json
// @Produce      json
// @Param        book  body      CreateBookRequest  true  "Book object"
// @Success      201   {object}  models.Book
// @Failure      400   {object}  map[string]string
// @Failure      401   {object}  map[string]string
// @Failure      500   {object}  map[string]string
// @Security     BearerAuth
// @Router       /books [post]
func (d *bookController) Create(c *gin.Context) {
	var req CreateBookRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	categoryUUID, err := uuid.Parse(req.CategoryID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid category_id format"})
		return
	}

	book := models.Book{
		Title:      req.Title,
		Author:     req.Author,
		Publisher:  req.Publisher,
		Year:       req.Year,
		CategoryID: categoryUUID,
	}
	if err := d.service.Create(&book); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, book)
}

// FindAll godoc
// @Summary      Get all books
// @Description  Retrieve a list of all books with optional filtering
// @Tags         books
// @Accept       json
// @Produce      json
// @Param        limit        query     int     false  "Limit results"
// @Param        offset       query     int     false  "Offset results"
// @Param        search       query     string  false  "Search query"
// @Param        category_id  query     string  false  "Filter by category ID"
// @Success      200          {array}   models.Book
// @Failure      500          {object}  map[string]string
// @Router       /books [get]
func (d *bookController) FindAll(c *gin.Context) {
	limitStr := c.DefaultQuery("limit", "10")
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit < 1 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid limit parameter"})
		return
	}

	offsetStr := c.DefaultQuery("offset", "0")
	offset, err := strconv.Atoi(offsetStr)
	search := c.Query("search")
	categoryID := c.Query("category_id")
	books, err := d.service.FindAll(limit, offset, search, categoryID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, books)
}

// FindByID godoc
// @Summary      Get book by ID
// @Description  Retrieve a specific book by its ID
// @Tags         books
// @Accept       json
// @Produce      json
// @Param        id     path      string  true  "Book ID"
// @Success      200    {object}  models.Book
// @Failure      404    {object}  map[string]string
// @Failure      500    {object}  map[string]string
// @Router       /books/{id} [get]
func (d *bookController) FindByID(c *gin.Context) {
	id := c.Param("id")
	book, err := d.service.FindByID(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, book)
}

// Update godoc
// @Summary      Update a book
// @Description  Update an existing book entry (requires authentication)
// @Tags         books
// @Accept       json
// @Produce      json
// @Param        id    path      string            true  "Book ID"
// @Param        book  body      UpdateBookRequest true  "Updated book object"
// @Success      200   {object}  models.Book
// @Failure      400   {object}  map[string]string
// @Failure      401   {object}  map[string]string
// @Failure      404   {object}  map[string]string
// @Failure      500   {object}  map[string]string
// @Security     BearerAuth
// @Router       /books/{id} [put]
func (d *bookController) Update(c *gin.Context) {
	id := c.Param("id")
	var req UpdateBookRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get existing book to merge updates
	existingBook, err := d.service.FindByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Book not found"})
		return
	}

	// Merge only provided fields
	if req.CategoryID != "" {
		categoryUUID, err := uuid.Parse(req.CategoryID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid category_id format"})
			return
		}
		existingBook.CategoryID = categoryUUID
	}
	if req.Title != "" {
		existingBook.Title = req.Title
	}
	if req.Author != "" {
		existingBook.Author = req.Author
	}
	if req.Publisher != "" {
		existingBook.Publisher = req.Publisher
	}
	if req.Year != 0 {
		existingBook.Year = req.Year
	}

	if err := d.service.Update(id, existingBook); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, existingBook)
}

// Delete godoc
// @Summary      Delete a book
// @Description  Delete a book by ID (requires authentication)
// @Tags         books
// @Accept       json
// @Produce      json
// @Param        id     path      string  true  "Book ID"
// @Success      200    {object}  map[string]string
// @Failure      401    {object}  map[string]string
// @Failure      404    {object}  map[string]string
// @Failure      500    {object}  map[string]string
// @Security     BearerAuth
// @Router       /books/{id} [delete]
func (d *bookController) Delete(c *gin.Context) {
	id := c.Param("id")
	if err := d.service.Delete(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Book deleted successfully"})
}
