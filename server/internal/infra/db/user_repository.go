package db

import (
	"context"
	"database/sql"
	"fmt"

	"example.com/open-monastery/internal/app/abstractions"
	"example.com/open-monastery/internal/app/appmodels"
	"example.com/open-monastery/internal/domain/models"
)

type UserRepository struct {
	db *sql.DB
}

var _ abstractions.UserRepository = (*UserRepository)(nil)

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) GetReadingsByUserId(
	ctx context.Context,
	userID int64,
	opts appmodels.ListOptions,
) ([]*models.Reading, error) {
	query := "SELECT " + readingColumns + ` FROM reading
		WHERE customer_id = ? AND id > ? ORDER BY id LIMIT ?`
	rows, err := r.db.QueryContext(ctx, query, userID, opts.AfterId, opts.Limit+1)
	if err != nil {
		return nil, fmt.Errorf("get readings by customer ID: %w", err)
	}
	defer rows.Close()
	readings := make([]*models.Reading, 0)
	for rows.Next() {
		reading, err := scanReading(rows)
		if err != nil {
			return nil, fmt.Errorf("scan reading: %w", err)
		}
		readings = append(readings, reading)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate readings by customer ID: %w", err)
	}
	return readings, nil
}
