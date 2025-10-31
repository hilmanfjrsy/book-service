package category

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/hilmanfjrsy/go-book/src/models"
)

type CategoryController interface {
	Create(c *gin.Context)
	FindAll(c *gin.Context)
}

type categoryController struct {
	service CategoryService
}

type CreateCategoryRequest struct {
	Name string `json:"name" binding:"required"`
}

func NewCategoryController() CategoryController {
	return &categoryController{service: NewCategoryService()}
}

// Create godoc
// @Summary      Create a new category
// @Description  Create a new category
// @Tags         categories
// @Accept       json
// @Produce      json
// @Param        category  body      CreateCategoryRequest  true  "Category object"
// @Success      201       {object}  models.Category
// @Failure      400       {object}  map[string]string
// @Failure      500       {object}  map[string]string
// @Security     BearerAuth
// @Router       /categories [post]
func (d *categoryController) Create(c *gin.Context) {
	var req CreateCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	category := models.Category{
		Name: req.Name,
	}
	if err := d.service.Create(&category); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, category)
}

// FindAll godoc
// @Summary      Get all categories
// @Description  Retrieve a list of all categories with pagination
// @Tags         categories
// @Accept       json
// @Produce      json
// @Param        limit   query     int  false  "Limit results"
// @Param        offset  query     int  false  "Offset results"
// @Success      200     {array}   models.Category
// @Failure      400     {object}  map[string]string
// @Failure      500     {object}  map[string]string
// @Security     BearerAuth
// @Router       /categories [get]
func (d *categoryController) FindAll(c *gin.Context) {
	limitStr := c.DefaultQuery("limit", "10")
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit < 1 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid limit parameter"})
		return
	}

	offsetStr := c.DefaultQuery("offset", "0")
	offset, err := strconv.Atoi(offsetStr)
	if err != nil || offset < 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid offset parameter"})
		return
	}

	categories, err := d.service.FindAll(limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, categories)
}
