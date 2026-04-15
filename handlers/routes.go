package handlers

import "github.com/gin-gonic/gin"

func RegisterRoutes(r *gin.Engine) {
	InitData()

	r.POST("/login", Login)
	r.POST("/register", Register)

	r.GET("/books", GetBooks)
	r.GET("/books/:id", GetBookByID)
	r.GET("/authors", GetAuthors)
	r.GET("/categories", GetCategories)

	auth := r.Group("/", AuthMiddleware())
	{
		auth.POST("/books", CreateBook)
		auth.PUT("/books/:id", UpdateBook)
		auth.DELETE("/books/:id", DeleteBook)

		auth.POST("/authors", CreateAuthor)
		auth.POST("/categories", CreateCategory)

		auth.GET("/books/favorites", GetFavorites)
		auth.PUT("/books/:id/favorites", AddFavorite)
		auth.DELETE("/books/:id/favorites", RemoveFavorite)
	}
}
