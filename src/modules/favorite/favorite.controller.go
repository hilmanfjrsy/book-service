package favorite

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/hilmanfjrsy/go-book/src/models"
)

type FavoriteController interface {
	Create(c *gin.Context)
	FindAll(c *gin.Context)
}

type favoriteController struct {
	service FavoriteService
}

type CreateFavoriteRequest struct {
	BookID string `json:"book_id" binding:"required"`
}

func NewFavoriteController() FavoriteController {
	return &favoriteController{service: NewFavoriteService()}
}

// Create godoc
// @Summary      Add a book to favorites
// @Description  Add a book to user's favorites (requires authentication)
// @Tags         favorites
// @Accept       json
// @Produce      json
// @Param        favorite  body      CreateFavoriteRequest  true  "Favorite object (only book_id required)"
// @Success      201       {object}  models.Favorite
// @Failure      400       {object}  map[string]string
// @Failure      401       {object}  map[string]string
// @Failure      500       {object}  map[string]string
// @Security     BearerAuth
// @Router       /favorites [post]
func (d *favoriteController) Create(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	var req CreateFavoriteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	bookUUID, err := uuid.Parse(req.BookID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid book_id format"})
		return
	}

	var favorite models.Favorite
	favorite.BookID = bookUUID
	if err := d.service.Create(userID.(string), &favorite); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, favorite)
}

// FindAll godoc
// @Summary      Get all favorites of the authenticated user
// @Description  Retrieve a list of all favorite books for the authenticated user
// @Tags         favorites
// @Accept       json
// @Produce      json
// @Success      200  {array}   models.Favorite
// @Failure      401  {object}  map[string]string
// @Failure      500  {object}  map[string]string
// @Security     BearerAuth
// @Router       /favorites [get]
func (d *favoriteController) FindAll(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	favorites, err := d.service.FindAllByUserID(userID.(string))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, favorites)
}
