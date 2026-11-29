package db

import (
	"context"
	"database/sql"
	"fmt"

	"example.com/open-monastery/internal/app/abstractions"
	"example.com/open-monastery/internal/app/appmodels"
	"example.com/open-monastery/internal/domain/enums"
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

func (r *UserRepository) GetMonks(
	ctx context.Context,
	monasteryID int64,
	opts appmodels.ListOptions,
) ([]*appmodels.MonkSummary, error) {
	query := `SELECT id, first_name, last_name, email FROM users
		WHERE monastery_id = ? AND user_type = ? AND id > ?`
	args := []any{monasteryID, enums.Monk, opts.AfterId}
	if opts.Search != "" {
		query += " AND LOCATE(?, CONCAT_WS(' ', first_name, last_name)) > 0"
		args = append(args, opts.Search)
	}
	query += " ORDER BY id LIMIT ?"
	args = append(args, opts.Limit+1)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("get monastery monks: %w", err)
	}
	defer rows.Close()

	monks := make([]*appmodels.MonkSummary, 0)
	for rows.Next() {
		var monk appmodels.MonkSummary
		if err := rows.Scan(&monk.Id, &monk.FirstName, &monk.LastName, &monk.Email); err != nil {
			return nil, fmt.Errorf("scan monk: %w", err)
		}
		monks = append(monks, &monk)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate monastery monks: %w", err)
	}
	return monks, nil
}
