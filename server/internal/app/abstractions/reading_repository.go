package abstractions

import (
	"context"
	"time"

	"example.com/open-monastery/internal/app/appmodels"
	"example.com/open-monastery/internal/domain/models"
)

type ReadingRepository interface {
	Add(ctx context.Context, reading *models.Reading) error
	GetReadings(ctx context.Context, monasteryID int64, pendingOnly bool, filter appmodels.ReadingFilter, opts appmodels.ListOptions) ([]*models.Reading, error)
	FindById(ctx context.Context, monasteryID, readingID int64, pendingOnly bool) (*models.Reading, error)
	Claim(ctx context.Context, monasteryID, readingID, monkID int64, assignedAt time.Time) error
	Assign(ctx context.Context, monasteryID, readingID, monkID int64, assignedAt time.Time) error
}
