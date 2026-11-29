package abstractions

import (
	"context"

	"example.com/open-monastery/internal/app/appmodels"
	"example.com/open-monastery/internal/domain/models"
)

type UserRepository interface {
	GetMonks(ctx context.Context, monasteryID int64, opts appmodels.ListOptions) ([]*appmodels.MonkSummary, error)
	GetReadingsByUserId(ctx context.Context, userID int64, opts appmodels.ListOptions) ([]*models.Reading, error)
}
