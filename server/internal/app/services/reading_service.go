package services

import (
	"context"
	"slices"
	"time"

	"example.com/open-monastery/internal/app/abstractions"
	"example.com/open-monastery/internal/app/apperr"
	"example.com/open-monastery/internal/app/appmodels"
	"example.com/open-monastery/internal/domain/enums"
	"example.com/open-monastery/internal/domain/models"
)

type ReadingService struct {
	repo abstractions.ReadingRepository
}

func NewReadingService(
	repo abstractions.ReadingRepository,
) *ReadingService {
	return &ReadingService{
		repo: repo,
	}
}

func (s *ReadingService) GetReadings(
	ctx context.Context,
	actor appmodels.Actor,
	filter appmodels.ReadingFilter,
	opts appmodels.ListOptions,
) (*appmodels.Paginated[*models.Reading], error) {
	monasteryID, err := readingMonastery(actor, enums.Manager, enums.Monk)
	if err != nil {
		return nil, err
	}
	if err := validateReadingFilter(filter); err != nil {
		return nil, err
	}
	opts, err = opts.Normalize()
	if err != nil {
		return nil, err
	}
	readings, err := s.repo.GetReadings(ctx, monasteryID, actor.Role == enums.Monk, filter, opts)
	if err != nil {
		return nil, err
	}
	return readingPage(readings, opts.Limit), nil
}

func (s *ReadingService) GetReading(ctx context.Context, actor appmodels.Actor, readingID int64) (*models.Reading, error) {
	monasteryID, err := readingMonastery(actor, enums.Manager, enums.Monk)
	if err != nil {
		return nil, err
	}
	if readingID <= 0 {
		return nil, apperr.NewBadRequest("reading.invalid_id", nil)
	}
	return s.repo.FindById(ctx, monasteryID, readingID, actor.Role == enums.Monk)
}

func (s *ReadingService) ClaimReading(ctx context.Context, actor appmodels.Actor, readingID int64) error {
	monasteryID, err := readingMonastery(actor, enums.Monk)
	if err != nil {
		return err
	}
	if readingID <= 0 {
		return apperr.NewBadRequest("reading.invalid_id", nil)
	}
	assignedAt := time.Now().UTC().Truncate(time.Microsecond)
	return s.repo.Claim(ctx, monasteryID, readingID, actor.Id, assignedAt)
}

func (s *ReadingService) AssignReading(ctx context.Context, actor appmodels.Actor, readingID, monkID int64) error {
	monasteryID, err := readingMonastery(actor, enums.Manager)
	if err != nil {
		return err
	}
	if readingID <= 0 || monkID <= 0 {
		return apperr.NewBadRequest("reading.invalid_assignment", nil)
	}
	assignedAt := time.Now().UTC().Truncate(time.Microsecond)
	return s.repo.Assign(ctx, monasteryID, readingID, monkID, assignedAt)
}

func readingPage(readings []*models.Reading, limit int) *appmodels.Paginated[*models.Reading] {
	var cursor *appmodels.Cursor
	hasMore := len(readings) > limit
	if hasMore {
		readings = readings[:limit]
		cursor = &appmodels.Cursor{
			ID: readings[len(readings)-1].Id,
		}
	}
	return appmodels.ToPage(readings, hasMore, cursor)
}

func readingMonastery(actor appmodels.Actor, roles ...enums.UserType) (int64, error) {
	if actor.Id <= 0 {
		return 0, apperr.NewUnauthorized("authentication.required", nil)
	}
	if !slices.Contains(roles, actor.Role) {
		return 0, apperr.NewForbidden("user_type.forbidden")
	}
	if actor.MonasteryId == nil || *actor.MonasteryId <= 0 {
		return 0, apperr.NewForbidden("monastery.required")
	}
	return *actor.MonasteryId, nil
}

func validateReadingFilter(filter appmodels.ReadingFilter) error {
	switch filter.Status {
	case "", enums.Pending, enums.Scheduled, enums.Cancelled, enums.Refunded:
	default:
		return apperr.NewBadRequest("reading.invalid_status", nil)
	}
	if filter.MonkId != nil && *filter.MonkId <= 0 {
		return apperr.NewBadRequest("reading.invalid_monk", nil)
	}
	return nil
}

func (s *ReadingService) CreateReading(
	ctx context.Context,
	bookId int64,
	customerId int64,
	monasteryId int64,
) (*models.Reading, error) {
	reading := models.NewReading(bookId, customerId, monasteryId)
	if err := s.repo.Add(ctx, reading); err != nil {
		return nil, err
	}

	return reading, nil
}
