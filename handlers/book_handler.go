package handlers

import (
	"net/http"
	"strconv"

	"bookstore/config"
	"bookstore/models"
	"github.com/gin-gonic/gin"
)

func GetBooks(c *gin.Context) {
	var books []models.Book

	page, _ := strconv.Atoi(c.Query("page"))
	limit, _ := strconv.Atoi(c.Query("limit"))

	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 5
	}

	offset := (page - 1) * limit

	config.DB.Offset(offset).Limit(limit).Find(&books)

	c.JSON(http.StatusOK, books)
}

func AddBook(c *gin.Context) {
	var book models.Book

	if err := c.ShouldBindJSON(&book); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if book.Title == "" || book.Price <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid data"})
		return
	}

	config.DB.Create(&book)

	c.JSON(http.StatusCreated, book)
}

func GetBook(c *gin.Context) {
	id := c.Param("id")

	var book models.Book

	if err := config.DB.First(&book, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}

	c.JSON(http.StatusOK, book)
}

func UpdateBook(c *gin.Context) {
	id := c.Param("id")

	var book models.Book
	if err := config.DB.First(&book, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}

	var input models.Book
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	book.Title = input.Title
	book.Price = input.Price
	book.AuthorID = input.AuthorID
	book.CategoryID = input.CategoryID

	config.DB.Save(&book)

	c.JSON(http.StatusOK, book)
}

func DeleteBook(c *gin.Context) {
	id := c.Param("id")

	config.DB.Delete(&models.Book{}, id)

	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}
