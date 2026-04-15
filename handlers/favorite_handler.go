package handlers

import (
	"net/http"
	"strconv"
	"time"

	"ginExample/models"

	"github.com/gin-gonic/gin"
)

var favoriteBooks = map[string]models.FavoriteBook{}

func favoriteKey(userID, bookID int) string {
	return strconv.Itoa(userID) + ":" + strconv.Itoa(bookID)
}

func GetFavorites(c *gin.Context) {
	userID := c.GetInt("user_id")
	page, limit := getPagination(c)

	mu.RLock()
	var items []BookResponse
	for _, fav := range favoriteBooks {
		if fav.UserID != userID {
			continue
		}
		book, ok := books[fav.BookID]
		if !ok {
			continue
		}
		items = append(items, toBookResponseLocked(book))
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

func AddFavorite(c *gin.Context) {
	userID := c.GetInt("user_id")

	bookID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid book id"})
		return
	}

	mu.Lock()
	defer mu.Unlock()

	if _, ok := books[bookID]; !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "book not found"})
		return
	}

	key := favoriteKey(userID, bookID)
	if _, exists := favoriteBooks[key]; exists {
		c.JSON(http.StatusConflict, gin.H{"error": "book already in favorites"})
		return
	}

	favoriteBooks[key] = models.FavoriteBook{
		UserID:    userID,
		BookID:    bookID,
		CreatedAt: time.Now(),
	}

	c.JSON(http.StatusOK, gin.H{"message": "book added to favorites"})
}

func RemoveFavorite(c *gin.Context) {
	userID := c.GetInt("user_id")

	bookID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid book id"})
		return
	}

	mu.Lock()
	defer mu.Unlock()

	key := favoriteKey(userID, bookID)
	if _, exists := favoriteBooks[key]; !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "book not in favorites"})
		return
	}

	delete(favoriteBooks, key)
	c.JSON(http.StatusOK, gin.H{"message": "book removed from favorites"})
}
