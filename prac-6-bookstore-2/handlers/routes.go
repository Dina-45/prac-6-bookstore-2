package handlers

import "github.com/gin-gonic/gin"

func RegisterRoutes(r *gin.Engine) {
	InitData()

	r.GET("/books", GetBooks)
	r.POST("/books", CreateBook)
	r.GET("/books/:id", GetBookByID)
	r.PUT("/books/:id", UpdateBook)
	r.DELETE("/books/:id", DeleteBook)

	r.GET("/authors", GetAuthors)
	r.POST("/authors", CreateAuthor)

	r.GET("/categories", GetCategories)
	r.POST("/categories", CreateCategory)
}
