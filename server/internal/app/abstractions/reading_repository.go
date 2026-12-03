package abstractions

import (
	"context"

	"example.com/open-monastery/internal/domain/models"
)

type ReadingRepository interface {
	Add(ctx context.Context, reading *models.Reading) error
}
