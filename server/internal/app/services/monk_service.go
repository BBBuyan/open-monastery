package services

import (
	"context"
	"time"

	"example.com/open-monastery/internal/app/abstractions"
	"example.com/open-monastery/internal/app/apperr"
	"example.com/open-monastery/internal/app/appmodels"
	"example.com/open-monastery/internal/domain/enums"
	"example.com/open-monastery/internal/domain/models"
)

type MonkService struct {
	repo abstractions.MonkRepository
}

func NewMonkService(repo abstractions.MonkRepository) *MonkService {
	return &MonkService{
		repo: repo,
	}
}

func (s *MonkService) GetReadings(
	ctx context.Context,
	actor appmodels.Actor,
	opts appmodels.ListOptions,
) (*appmodels.Paginated[*models.Reading], error) {
	monasteryID, err := s.monasteryID(actor)
	if err != nil {
		return nil, err
	}
	opts, err = opts.Normalize()
	if err != nil {
		return nil, err
	}
	readings, err := s.repo.GetReadings(ctx, monasteryID, actor.Id, opts)
	if err != nil {
		return nil, err
	}
	var cursor *appmodels.Cursor
	hasMore := len(readings) > opts.Limit
	if hasMore {
		readings = readings[:opts.Limit]
		cursor = &appmodels.Cursor{ID: readings[len(readings)-1].Id}
	}
	return appmodels.ToPage(readings, hasMore, cursor), nil
}

func (s *MonkService) GetReading(ctx context.Context, actor appmodels.Actor, readingID int64) (*models.Reading, error) {
	monasteryID, err := s.monasteryID(actor)
	if err != nil {
		return nil, err
	}
	if readingID <= 0 {
		return nil, apperr.NewBadRequest("reading.invalid_id", nil)
	}
	return s.repo.FindReadingById(ctx, monasteryID, actor.Id, readingID)
}

func (s *MonkService) ClaimReading(ctx context.Context, actor appmodels.Actor, readingID int64) error {
	monasteryID, err := s.monasteryID(actor)
	if err != nil {
		return err
	}
	if readingID <= 0 {
		return apperr.NewBadRequest("reading.invalid_id", nil)
	}
	assignedAt := time.Now().UTC().Truncate(time.Microsecond)
	return s.repo.ClaimReading(ctx, monasteryID, readingID, actor.Id, assignedAt)
}

func (s *MonkService) monasteryID(actor appmodels.Actor) (int64, error) {
	if actor.Id <= 0 {
		return 0, apperr.NewUnauthorized("authentication.required", nil)
	}
	if actor.Role != enums.Monk {
		return 0, apperr.NewForbidden("user_type.forbidden")
	}
	if actor.MonasteryId == nil || *actor.MonasteryId <= 0 {
		return 0, apperr.NewForbidden("monastery.required")
	}
	return *actor.MonasteryId, nil
}
