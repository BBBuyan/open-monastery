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

type ManagerService struct {
	repo abstractions.ManagerRepository
}

func NewManagerService(repo abstractions.ManagerRepository) *ManagerService {
	return &ManagerService{repo: repo}
}

func (s *ManagerService) GetBooks(
	ctx context.Context,
	actor appmodels.Actor,
	opts appmodels.ListOptions,
	categoryIDs []int64,
) (*appmodels.Paginated[*appmodels.BookWithCategories], error) {
	monasteryID, err := s.monasteryID(actor)
	if err != nil {
		return nil, err
	}
	opts, err = opts.Normalize()
	if err != nil {
		return nil, err
	}
	if len(categoryIDs) > 100 {
		return nil, apperr.NewBadRequest("category.too_many_filters", nil)
	}
	for _, categoryID := range categoryIDs {
		if categoryID <= 0 {
			return nil, apperr.NewBadRequest("category.invalid_id", nil)
		}
	}
	books, err := s.repo.GetBooks(ctx, monasteryID, opts, categoryIDs)
	if err != nil {
		return nil, err
	}
	var cursor *appmodels.Cursor
	hasMore := len(books) > opts.Limit
	if hasMore {
		books = books[:opts.Limit]
		cursor = &appmodels.Cursor{ID: books[len(books)-1].Id}
	}
	return appmodels.ToPage(books, hasMore, cursor), nil
}

func (s *ManagerService) GetMonks(
	ctx context.Context,
	actor appmodels.Actor,
	opts appmodels.ListOptions,
) (*appmodels.Paginated[*appmodels.MonkSummary], error) {
	monasteryID, err := s.monasteryID(actor)
	if err != nil {
		return nil, err
	}
	opts, err = opts.Normalize()
	if err != nil {
		return nil, err
	}
	monks, err := s.repo.GetMonks(ctx, monasteryID, opts)
	if err != nil {
		return nil, err
	}
	var cursor *appmodels.Cursor
	hasMore := len(monks) > opts.Limit
	if hasMore {
		monks = monks[:opts.Limit]
		cursor = &appmodels.Cursor{ID: monks[len(monks)-1].Id}
	}
	return appmodels.ToPage(monks, hasMore, cursor), nil
}

func (s *ManagerService) GetReadings(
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
	readings, err := s.repo.GetReadings(ctx, monasteryID, opts)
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

func (s *ManagerService) GetReading(ctx context.Context, actor appmodels.Actor, readingID int64) (*models.Reading, error) {
	monasteryID, err := s.monasteryID(actor)
	if err != nil {
		return nil, err
	}
	if readingID <= 0 {
		return nil, apperr.NewBadRequest("reading.invalid_id", nil)
	}
	return s.repo.FindReadingById(ctx, monasteryID, readingID)
}

func (s *ManagerService) AssignReading(ctx context.Context, actor appmodels.Actor, readingID, monkID int64) error {
	monasteryID, err := s.monasteryID(actor)
	if err != nil {
		return err
	}
	if readingID <= 0 || monkID <= 0 {
		return apperr.NewBadRequest("reading.invalid_assignment", nil)
	}
	assignedAt := time.Now().UTC().Truncate(time.Microsecond)
	return s.repo.AssignReading(ctx, monasteryID, readingID, monkID, assignedAt)
}

func (s *ManagerService) monasteryID(actor appmodels.Actor) (int64, error) {
	if actor.Id <= 0 {
		return 0, apperr.NewUnauthorized("authentication.required", nil)
	}
	if actor.Role != enums.Manager {
		return 0, apperr.NewForbidden("user_type.forbidden")
	}
	if actor.MonasteryId == nil || *actor.MonasteryId <= 0 {
		return 0, apperr.NewForbidden("monastery.required")
	}
	return *actor.MonasteryId, nil
}
