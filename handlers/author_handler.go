package handlers

import (
	"net/http"
	"sort"
	"strings"

	"ginExample/models"

	"github.com/gin-gonic/gin"
)

type AuthorRequest struct {
	Name string `json:"name"`
}

func GetAuthors(c *gin.Context) {
	mu.RLock()
	items := make([]models.Author, 0, len(authors))
	for _, a := range authors {
		items = append(items, a)
	}
	mu.RUnlock()

	sort.Slice(items, func(i, j int) bool { return items[i].ID < items[j].ID })
	c.JSON(http.StatusOK, items)
}

func CreateAuthor(c *gin.Context) {
	var req AuthorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid json body"})
		return
	}

	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name is required"})
		return
	}

	mu.Lock()
	defer mu.Unlock()

	for _, a := range authors {
		if strings.EqualFold(a.Name, req.Name) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "author already exists"})
			return
		}
	}

	author := addAuthorLocked(req.Name)
	c.JSON(http.StatusCreated, author)
}
