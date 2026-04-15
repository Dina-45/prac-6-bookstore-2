package handlers

import (
	"sort"
	"strings"
	"sync"

	"ginExample/models"
)

var (
	mu sync.RWMutex

	books      = map[int]models.Book{}
	authors    = map[int]models.Author{}
	categories = map[int]models.Category{}

	nextBookID     = 1
	nextAuthorID   = 1
	nextCategoryID = 1
)

func InitData() {
	mu.Lock()
	defer mu.Unlock()

	if len(authors) > 0 || len(categories) > 0 || len(books) > 0 {
		return
	}

	a1 := addAuthorLocked("J.K. Rowling")
	a2 := addAuthorLocked("George Orwell")
	a3 := addAuthorLocked("Harper Lee")

	c1 := addCategoryLocked("Fiction")
	c2 := addCategoryLocked("Dystopian")
	c3 := addCategoryLocked("Classic")

	addBookLocked("Harry Potter and the Philosopher's Stone", a1.ID, c1.ID, 29.99)
	addBookLocked("1984", a2.ID, c2.ID, 19.99)
	addBookLocked("To Kill a Mockingbird", a3.ID, c3.ID, 24.50)
}

func addAuthorLocked(name string) models.Author {
	a := models.Author{ID: nextAuthorID, Name: name}
	authors[a.ID] = a
	nextAuthorID++
	return a
}

func addCategoryLocked(name string) models.Category {
	c := models.Category{ID: nextCategoryID, Name: name}
	categories[c.ID] = c
	nextCategoryID++
	return c
}

func addBookLocked(title string, authorID, categoryID int, price float64) models.Book {
	b := models.Book{
		ID:         nextBookID,
		Title:      title,
		AuthorID:   authorID,
		CategoryID: categoryID,
		Price:      price,
	}
	books[b.ID] = b
	nextBookID++
	return b
}

func sortedAuthorsLocked() []models.Author {
	items := make([]models.Author, 0, len(authors))
	for _, a := range authors {
		items = append(items, a)
	}
	sort.Slice(items, func(i, j int) bool { return items[i].ID < items[j].ID })
	return items
}

func sortedCategoriesLocked() []models.Category {
	items := make([]models.Category, 0, len(categories))
	for _, c := range categories {
		items = append(items, c)
	}
	sort.Slice(items, func(i, j int) bool { return items[i].ID < items[j].ID })
	return items
}

func getAuthorNameLocked(id int) string {
	if a, ok := authors[id]; ok {
		return a.Name
	}
	return ""
}

func getCategoryNameLocked(id int) string {
	if c, ok := categories[id]; ok {
		return c.Name
	}
	return ""
}

func containsIgnoreCase(text, sub string) bool {
	return strings.Contains(strings.ToLower(text), strings.ToLower(sub))
}
