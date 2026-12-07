package appmodels

import "example.com/open-monastery/internal/domain/models"

type BookWithCategories struct {
	*models.Book
	Categories []*models.Category
}
