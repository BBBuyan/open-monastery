package services

import (
	"context"

	"example.com/open-monastery/internal/app/abstractions"
	"example.com/open-monastery/internal/app/apperr"
	"example.com/open-monastery/internal/app/appmodels"
	"example.com/open-monastery/internal/domain/models"
)

type UserService struct {
	repo abstractions.UserRepository
}

func NewUserService(repo abstractions.UserRepository) *UserService {
	return &UserService{repo: repo}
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
