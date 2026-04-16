package handlers

import (
	"net/http"
	"strconv"

	"bookstore/config"
	"bookstore/models"

	"github.com/gin-gonic/gin"
)

func getUserID(c *gin.Context) (uint, error) {
	userID := c.GetHeader("X-User-ID")
	id, err := strconv.Atoi(userID)
	return uint(id), err
}

func GetFavorites(c *gin.Context) {
	userID, err := getUserID(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return
	}

	page, _ := strconv.Atoi(c.Query("page"))
	limit, _ := strconv.Atoi(c.Query("limit"))

	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 5
	}

	offset := (page - 1) * limit

	var books []models.Book

	config.DB.
		Table("favorites").
		Select("books.*").
		Joins("join books on books.id = favorites.book_id").
		Where("favorites.user_id = ?", userID).
		Offset(offset).
		Limit(limit).
		Scan(&books)

	c.JSON(http.StatusOK, books)
}

func AddFavorite(c *gin.Context) {
	userID, err := getUserID(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return
	}

	bookID, _ := strconv.Atoi(c.Param("bookId"))

	fav := models.Favorite{
		UserID: userID,
		BookID: uint(bookID),
	}

	config.DB.Create(&fav)

	c.JSON(http.StatusOK, gin.H{"message": "added"})
}

func RemoveFavorite(c *gin.Context) {
	userID, err := getUserID(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return
	}

	bookID, _ := strconv.Atoi(c.Param("bookId"))

	config.DB.Where("user_id = ? AND book_id = ?", userID, bookID).
		Delete(&models.Favorite{})

	c.JSON(http.StatusOK, gin.H{"message": "removed"})
}
