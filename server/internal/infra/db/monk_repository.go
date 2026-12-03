package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"example.com/open-monastery/internal/app/abstractions"
	"example.com/open-monastery/internal/app/apperr"
	"example.com/open-monastery/internal/app/appmodels"
	"example.com/open-monastery/internal/domain/enums"
	"example.com/open-monastery/internal/domain/models"
)

type MonkRepository struct {
	db *sql.DB
}

var _ abstractions.MonkRepository = (*MonkRepository)(nil)

func NewMonkRepository(db *sql.DB) *MonkRepository {
	return &MonkRepository{db: db}
}

func (r *MonkRepository) GetReadings(
	ctx context.Context,
	monasteryID, monkID int64,
	opts appmodels.ListOptions,
) ([]*models.Reading, error) {
	query := "SELECT " + readingColumns + ` FROM reading
		WHERE monastery_id = ? AND id > ?
		AND ((status = ? AND monk_id IS NULL) OR monk_id = ?)
		ORDER BY id LIMIT ?`

	rows, err := r.db.QueryContext(ctx, query, monasteryID, opts.AfterId, enums.Pending, monkID, opts.Limit+1)
	if err != nil {
		return nil, fmt.Errorf("get monk readings: %w", err)
	}
	defer rows.Close()
	readings := make([]*models.Reading, 0)
	for rows.Next() {
		reading, err := scanReading(rows)
		if err != nil {
			return nil, fmt.Errorf("scan monk reading: %w", err)
		}
		readings = append(readings, reading)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate monk readings: %w", err)
	}
	return readings, nil
}

func (r *MonkRepository) FindReadingById(ctx context.Context, monasteryID, monkID, readingID int64) (*models.Reading, error) {
	query := "SELECT " + readingColumns + ` FROM reading
		WHERE id = ? AND monastery_id = ?
		AND ((status = ? AND monk_id IS NULL) OR monk_id = ?)`
	reading, err := scanReading(r.db.QueryRowContext(ctx, query, readingID, monasteryID, enums.Pending, monkID))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperr.NewNotFound("reading.not_found", nil)
	}
	if err != nil {
		return nil, fmt.Errorf("find monk reading: %w", err)
	}
	return reading, nil
}

func (r *MonkRepository) ClaimReading(ctx context.Context, monasteryID, readingID, monkID int64, assignedAt time.Time) error {
	result, err := r.db.ExecContext(ctx,
		`UPDATE reading r
		JOIN users u ON u.id = ? AND u.monastery_id = r.monastery_id AND u.user_type = ?
		SET r.monk_id = u.id, r.status = ?, r.assigned_at = ?
		WHERE r.id = ? AND r.monastery_id = ? AND r.monk_id IS NULL AND r.status = ?`,
		monkID, enums.Monk, enums.Scheduled, assignedAt, readingID, monasteryID, enums.Pending,
	)
	if err != nil {
		return translateWriteError("ClaimReading", err)
	}
	updated, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get number of claimed readings: %w", err)
	}
	if updated != 0 {
		return nil
	}

	var member bool
	err = r.db.QueryRowContext(ctx,
		`SELECT EXISTS(SELECT 1 FROM users WHERE id = ? AND monastery_id = ? AND user_type = ?)`,
		monkID, monasteryID, enums.Monk,
	).Scan(&member)
	if err != nil {
		return fmt.Errorf("check monk monastery: %w", err)
	}
	if !member {
		return apperr.NewForbidden("monastery.forbidden")
	}

	var assignee sql.NullInt64
	err = r.db.QueryRowContext(ctx,
		"SELECT monk_id FROM reading WHERE id = ? AND monastery_id = ?", readingID, monasteryID,
	).Scan(&assignee)
	if errors.Is(err, sql.ErrNoRows) {
		return apperr.NewNotFound("reading.not_found", nil)
	}
	if err != nil {
		return fmt.Errorf("get reading assignee: %w", err)
	}
	if assignee.Valid {
		return apperr.NewConflict("reading.already_claimed", nil)
	}
	return apperr.NewConflict("reading.not_claimable", nil)
}
