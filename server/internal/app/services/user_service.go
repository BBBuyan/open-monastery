package services

import (
	"context"

	"example.com/open-monastery/internal/app/abstractions"
	"example.com/open-monastery/internal/app/apperr"
	"example.com/open-monastery/internal/app/appmodels"
	"example.com/open-monastery/internal/domain/enums"
	"example.com/open-monastery/internal/domain/models"
)

type UserService struct {
	repo abstractions.UserRepository
}

func NewUserService(repo abstractions.UserRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) GetMonks(
	ctx context.Context,
	actor appmodels.Actor,
	opts appmodels.ListOptions,
) (*appmodels.Paginated[*appmodels.MonkSummary], error) {
	if actor.Id <= 0 {
		return nil, apperr.NewUnauthorized("authentication.required", nil)
	}
	if actor.Role != enums.Manager {
		return nil, apperr.NewForbidden("user_type.forbidden")
	}
	if actor.MonasteryId == nil || *actor.MonasteryId <= 0 {
		return nil, apperr.NewForbidden("monastery.required")
	}
	opts, err := opts.Normalize()
	if err != nil {
		return nil, err
	}
	monks, err := s.repo.GetMonks(ctx, *actor.MonasteryId, opts)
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

func (s *UserService) GetMyReadings(
	ctx context.Context,
	actor appmodels.Actor,
	opts appmodels.ListOptions,
) (*appmodels.Paginated[*models.Reading], error) {
	if actor.Id <= 0 {
		return nil, apperr.NewUnauthorized("authentication.required", nil)
	}
	opts, err := opts.Normalize()
	if err != nil {
		return nil, err
	}
	readings, err := s.repo.GetReadingsByUserId(ctx, actor.Id, opts)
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

func (s *UserService) CreateReading() {

}
