package handlers

import (
	"net/http"
	"strconv"
	"strings"

	"bookstore/models"

	"github.com/gin-gonic/gin"
)

type BookRequest struct {
	Title      string  `json:"title"`
	AuthorID   int     `json:"author_id"`
	CategoryID int     `json:"category_id"`
	Price      float64 `json:"price"`
}

type BookResponse struct {
	ID           int     `json:"id"`
	Title        string  `json:"title"`
	AuthorID     int     `json:"author_id"`
	AuthorName   string  `json:"author_name"`
	CategoryID   int     `json:"category_id"`
	CategoryName string  `json:"category_name"`
	Price        float64 `json:"price"`
}

func toBookResponseLocked(b models.Book) BookResponse {
	return BookResponse{
		ID:           b.ID,
		Title:        b.Title,
		AuthorID:     b.AuthorID,
		AuthorName:   getAuthorNameLocked(b.AuthorID),
		CategoryID:   b.CategoryID,
		CategoryName: getCategoryNameLocked(b.CategoryID),
		Price:        b.Price,
	}
}

func getPagination(c *gin.Context) (int, int) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	return page, limit
}

func GetBooks(c *gin.Context) {
	page, limit := getPagination(c)
	categoryFilter := strings.TrimSpace(c.Query("category"))
	authorFilter := strings.TrimSpace(c.Query("author"))
	titleFilter := strings.TrimSpace(c.Query("title"))

	mu.RLock()
	items := make([]BookResponse, 0, len(books))

	for _, b := range books {
		authorName := getAuthorNameLocked(b.AuthorID)
		categoryName := getCategoryNameLocked(b.CategoryID)

		if categoryFilter != "" && !strings.EqualFold(categoryName, categoryFilter) {
			continue
		}
		if authorFilter != "" && !containsIgnoreCase(authorName, authorFilter) {
			continue
		}
		if titleFilter != "" && !containsIgnoreCase(b.Title, titleFilter) {
			continue
		}

		items = append(items, toBookResponseLocked(b))
	}
	mu.RUnlock()

	for i := 0; i < len(items)-1; i++ {
		for j := i + 1; j < len(items); j++ {
			if items[i].ID > items[j].ID {
				items[i], items[j] = items[j], items[i]
			}
		}
	}

	total := len(items)
	start := (page - 1) * limit
	if start > total {
		start = total
	}
	end := start + limit
	if end > total {
		end = total
	}

	result := []BookResponse{}
	if start < end {
		result = items[start:end]
	}

	c.JSON(http.StatusOK, gin.H{
		"page":  page,
		"limit": limit,
		"total": total,
		"data":  result,
	})
}

func GetBookByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid book id"})
		return
	}

	mu.RLock()
	book, ok := books[id]
	if !ok {
		mu.RUnlock()
		c.JSON(http.StatusNotFound, gin.H{"error": "book not found"})
		return
	}
	resp := toBookResponseLocked(book)
	mu.RUnlock()

	c.JSON(http.StatusOK, resp)
}

func CreateBook(c *gin.Context) {
	var req BookRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid json body"})
		return
	}

	req.Title = strings.TrimSpace(req.Title)
	if req.Title == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "title is required"})
		return
	}
	if req.AuthorID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "author_id is required"})
		return
	}
	if req.CategoryID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "category_id is required"})
		return
	}
	if req.Price <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "price must be greater than 0"})
		return
	}

	mu.Lock()
	defer mu.Unlock()

	if _, ok := authors[req.AuthorID]; !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "author not found"})
		return
	}
	if _, ok := categories[req.CategoryID]; !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "category not found"})
		return
	}

	book := addBookLocked(req.Title, req.AuthorID, req.CategoryID, req.Price)
	c.JSON(http.StatusCreated, toBookResponseLocked(book))
}

func UpdateBook(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid book id"})
		return
	}

	var req BookRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid json body"})
		return
	}

	req.Title = strings.TrimSpace(req.Title)
	if req.Title == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "title is required"})
		return
	}
	if req.AuthorID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "author_id is required"})
		return
	}
	if req.CategoryID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "category_id is required"})
		return
	}
	if req.Price <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "price must be greater than 0"})
		return
	}

	mu.Lock()
	defer mu.Unlock()

	_, ok := books[id]
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "book not found"})
		return
	}
	if _, ok := authors[req.AuthorID]; !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "author not found"})
		return
	}
	if _, ok := categories[req.CategoryID]; !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "category not found"})
		return
	}

	books[id] = models.Book{
		ID:         id,
		Title:      req.Title,
		AuthorID:   req.AuthorID,
		CategoryID: req.CategoryID,
		Price:      req.Price,
	}

	c.JSON(http.StatusOK, toBookResponseLocked(books[id]))
}

func DeleteBook(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid book id"})
		return
	}

	mu.Lock()
	defer mu.Unlock()

	if _, ok := books[id]; !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "book not found"})
		return
	}

	delete(books, id)
	c.JSON(http.StatusOK, gin.H{"message": "book deleted"})
}
