package handlers

import (
	"net/http"
	"sort"
	"strings"

	"ginExample/models"

	"github.com/gin-gonic/gin"
)

type CategoryRequest struct {
	Name string `json:"name"`
}

func GetCategories(c *gin.Context) {
	mu.RLock()
	items := make([]models.Category, 0, len(categories))
	for _, cat := range categories {
		items = append(items, cat)
	}
	mu.RUnlock()

	sort.Slice(items, func(i, j int) bool { return items[i].ID < items[j].ID })
	c.JSON(http.StatusOK, items)
}

func CreateCategory(c *gin.Context) {
	var req CategoryRequest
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

	for _, cat := range categories {
		if strings.EqualFold(cat.Name, req.Name) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "category already exists"})
			return
		}
	}

	category := addCategoryLocked(req.Name)
	c.JSON(http.StatusCreated, category)
}
