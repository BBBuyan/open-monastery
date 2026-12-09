package abstractions

import (
	"context"
	"time"

	"example.com/open-monastery/internal/app/appmodels"
	"example.com/open-monastery/internal/domain/models"
)

type ManagerRepository interface {
	GetBooks(ctx context.Context, monasteryID int64, opts appmodels.ListOptions, categoryIDs []int64) ([]*appmodels.BookWithCategories, error)
	GetMonks(ctx context.Context, monasteryID int64, opts appmodels.ListOptions) ([]*appmodels.MonkSummary, error)
	GetReadings(ctx context.Context, monasteryID int64, opts appmodels.ListOptions) ([]*models.Reading, error)
	FindReadingById(ctx context.Context, monasteryID, readingID int64) (*models.Reading, error)
	AssignReading(ctx context.Context, monasteryID, readingID, monkID int64, assignedAt time.Time) error
}
