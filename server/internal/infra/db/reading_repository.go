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

type ReadingRepository struct {
	db *sql.DB
}

var _ abstractions.ReadingRepository = (*ReadingRepository)(nil)

func NewReadingRepository(db *sql.DB) *ReadingRepository {
	return &ReadingRepository{
		db: db,
	}
}

func (r *ReadingRepository) Add(
	ctx context.Context,
	reading *models.Reading,
) error {
	query := `
		INSERT INTO reading (book_id, monk_id, customer_id, status, created_at, assigned_at, monastery_id)
			SELECT b.id, ?, ?, ?, ?, ?, b.monastery_id
			FROM book b
			WHERE b.id = ? AND b.monastery_id = ?
		`
	result, err := r.db.ExecContext(
		ctx,
		query,
		reading.MonkId,
		reading.CustomerId,
		reading.Status,
		reading.CreatedAt,
		reading.AssignedAt,
		reading.BookId,
		reading.MonasteryId,
	)

	if err != nil {
		return translateWriteError("AddReading", err)
	}
	added, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get number of readings added: %w", err)
	}
	if added == 0 {
		return apperr.NewInvalid("book does not exist or does not belong to the monastery", nil)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("get inserted reading ID: %w", err)
	}
	reading.Id = id

	return nil
}

func (r *ReadingRepository) Claim(ctx context.Context, monasteryID, readingID, monkID int64, assignedAt time.Time) error {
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

func (r *ReadingRepository) Assign(ctx context.Context, monasteryID, readingID, monkID int64, assignedAt time.Time) error {
	result, err := r.db.ExecContext(ctx, `
		UPDATE reading r
		JOIN users u ON u.id = ? AND u.monastery_id = r.monastery_id AND u.user_type = ?
		SET r.monk_id = u.id, r.status = ?, r.assigned_at = ?
		WHERE r.id = ? AND r.monastery_id = ?
			AND r.status = ? AND r.monk_id IS NULL
	`, monkID, enums.Monk, enums.Scheduled, assignedAt, readingID, monasteryID, enums.Pending)
	if err != nil {
		return translateWriteError("assign reading", err)
	}
	updated, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get number of assigned readings: %w", err)
	}
	if updated != 0 {
		return nil
	}

	var eligible bool
	err = r.db.QueryRowContext(ctx, `
		SELECT u.id IS NOT NULL
		FROM reading r
		LEFT JOIN users u ON u.id = ? AND u.monastery_id = r.monastery_id AND u.user_type = ?
		WHERE r.id = ? AND r.monastery_id = ?
	`, monkID, enums.Monk, readingID, monasteryID).Scan(&eligible)
	if errors.Is(err, sql.ErrNoRows) {
		return apperr.NewNotFound("reading.not_found", nil)
	}
	if err != nil {
		return fmt.Errorf("check reading assignment: %w", err)
	}
	if !eligible {
		return apperr.NewNotFound("monk.not_found", nil)
	}
	return apperr.NewConflict("reading.not_assignable", nil)
}

const readingColumns = "id, book_id, monk_id, customer_id, status, created_at, assigned_at, monastery_id"

func (r *ReadingRepository) GetReadings(
	ctx context.Context,
	monasteryID int64,
	pendingOnly bool,
	filter appmodels.ReadingFilter,
	opts appmodels.ListOptions,
) ([]*models.Reading, error) {
	query := "SELECT " + readingColumns + " FROM reading WHERE monastery_id = ? AND id > ?"
	args := []any{monasteryID, opts.AfterId}
	if pendingOnly {
		query += " AND status = ? AND monk_id IS NULL"
		args = append(args, enums.Pending)
	}
	if filter.Status != "" {
		query += " AND status = ?"
		args = append(args, filter.Status)
	}
	if filter.MonkId != nil {
		query += " AND monk_id = ?"
		args = append(args, *filter.MonkId)
	}
	query += " ORDER BY id LIMIT ?"
	args = append(args, opts.Limit+1)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("get monastery readings: %w", err)
	}
	defer rows.Close()
	readings := make([]*models.Reading, 0)
	for rows.Next() {
		reading, err := scanReading(rows)
		if err != nil {
			return nil, fmt.Errorf("scan monastery reading: %w", err)
		}
		readings = append(readings, reading)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate monastery readings: %w", err)
	}
	return readings, nil
}

func (r *ReadingRepository) FindById(ctx context.Context, monasteryID, readingID int64, pendingOnly bool) (*models.Reading, error) {
	query := "SELECT " + readingColumns + " FROM reading WHERE id = ? AND monastery_id = ?"
	args := []any{readingID, monasteryID}
	if pendingOnly {
		query += " AND status = ? AND monk_id IS NULL"
		args = append(args, enums.Pending)
	}
	reading, err := scanReading(r.db.QueryRowContext(ctx, query, args...))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperr.NewNotFound("reading.not_found", nil)
	}
	if err != nil {
		return nil, fmt.Errorf("find monastery reading: %w", err)
	}
	return reading, nil
}

func scanReading(row interface{ Scan(...any) error }) (*models.Reading, error) {
	var reading models.Reading
	err := row.Scan(
		&reading.Id,
		&reading.BookId,
		&reading.MonkId,
		&reading.CustomerId,
		&reading.Status,
		&reading.CreatedAt,
		&reading.AssignedAt,
		&reading.MonasteryId,
	)
	return &reading, err
}
