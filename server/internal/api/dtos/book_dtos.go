package dtos

import (
	"time"

	"example.com/open-monastery/internal/app/appmodels"
	"example.com/open-monastery/internal/domain/models"
)

type BookResponse struct {
	Id          int64  `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Price       uint32 `json:"price"`
	MonasteryId int64  `json:"monastery_id"`
}

func NewBookResponse(book *models.Book) BookResponse {
	return BookResponse{
		Id:          book.Id,
		Name:        book.Name,
		Description: book.Description,
		Price:       book.Price,
		MonasteryId: book.MonasteryId,
	}
}

func NewBookPageResponse(page *appmodels.Paginated[*models.Book]) appmodels.Paginated[BookResponse] {
	books := make([]BookResponse, len(page.Data))
	for i, book := range page.Data {
		books[i] = NewBookResponse(book)
	}
	return appmodels.Paginated[BookResponse]{Data: books, Pagination: page.Pagination}
}

type ManagerBookResponse struct {
	BookResponse
	CreatedBy  *string            `json:"created_by"`
	CreatedAt  time.Time          `json:"created_at"`
	Categories []*models.Category `json:"categories"`
}

func NewManagerBookResponse(book *appmodels.BookWithCategories) ManagerBookResponse {
	categories := make([]*models.Category, 0, len(book.Categories))
	categories = append(categories, book.Categories...)
	return ManagerBookResponse{
		BookResponse: NewBookResponse(book.Book),
		CreatedBy:    book.CreatedBy,
		CreatedAt:    book.CreatedAt,
		Categories:   categories,
	}
}

type CreateBookRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Price       uint32 `json:"price"`
}

type UpdateBookRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Price       uint32 `json:"price"`
}

type BooksURI struct {
	MonasteryId int64 `uri:"id" binding:"required,min=1"`
}

type BookURI struct {
	BooksURI
	BookId int64 `uri:"bookId" binding:"required,min=1"`
}
