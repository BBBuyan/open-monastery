package abstractions

import (
	"context"
	"time"

	"example.com/open-monastery/internal/app/appmodels"
	"example.com/open-monastery/internal/domain/models"
)

type MonkRepository interface {
	GetReadings(ctx context.Context, monasteryID, monkID int64, opts appmodels.ListOptions) ([]*models.Reading, error)
	FindReadingById(ctx context.Context, monasteryID, monkID, readingID int64) (*models.Reading, error)
	ClaimReading(ctx context.Context, monasteryID, readingID, monkID int64, assignedAt time.Time) error
}
