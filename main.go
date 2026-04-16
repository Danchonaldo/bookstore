package main

import (
	"bookstore/config"
	"bookstore/handlers"
	"bookstore/models"

	"github.com/gin-gonic/gin"
)

func main() {
	config.ConnectDB()

	config.DB.AutoMigrate(
		&models.Book{},
		&models.Author{},
		&models.Category{},
		&models.Favorite{},
	)

	r := gin.Default()

	r.GET("/books", handlers.GetBooks)
	r.POST("/books", handlers.AddBook)
	r.GET("/books/:id", handlers.GetBook)
	r.PUT("/books/:id", handlers.UpdateBook)
	r.DELETE("/books/:id", handlers.DeleteBook)

	r.GET("/authors", handlers.GetAuthors)
	r.POST("/authors", handlers.AddAuthor)

	r.GET("/categories", handlers.GetCategories)
	r.POST("/categories", handlers.AddCategory)

	r.GET("/books/favorites", handlers.GetFavorites)
	r.PUT("/favorites/:bookId", handlers.AddFavorite)
	r.DELETE("/favorites/:bookId", handlers.RemoveFavorite)

	r.Run(":8080")
}
