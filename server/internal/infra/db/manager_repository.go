package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"example.com/open-monastery/internal/app/abstractions"
	"example.com/open-monastery/internal/app/apperr"
	"example.com/open-monastery/internal/app/appmodels"
	"example.com/open-monastery/internal/domain/enums"
	"example.com/open-monastery/internal/domain/models"
)

type ManagerRepository struct {
	db *sql.DB
}

var _ abstractions.ManagerRepository = (*ManagerRepository)(nil)

func NewManagerRepository(db *sql.DB) *ManagerRepository {
	return &ManagerRepository{db: db}
}

func (r *ManagerRepository) GetBooks(
	ctx context.Context,
	monasteryID int64,
	opts appmodels.ListOptions,
	categoryIDs []int64,
) ([]*appmodels.BookWithCategories, error) {
	query := `SELECT id, name, description, price, monastery_id, created_by, created_at
		FROM book WHERE monastery_id = ? AND id > ?`
	args := []any{monasteryID, opts.AfterId}
	if len(categoryIDs) > 0 {
		categoryPlaceholders := make([]string, len(categoryIDs))
		for i, categoryID := range categoryIDs {
			categoryPlaceholders[i] = "?"
			args = append(args, categoryID)
		}
		query += ` AND EXISTS (
			SELECT 1 FROM category_book cb
			JOIN category c ON c.id = cb.category_id AND c.monastery_id = book.monastery_id
			WHERE cb.book_id = book.id AND c.id IN (` + strings.Join(categoryPlaceholders, ",") + `)
		)`
	}
	if opts.Search != "" {
		query += ` AND (LOCATE(?, name) > 0 OR LOCATE(?, description) > 0)`
		args = append(args, opts.Search, opts.Search)
	}
	query += " ORDER BY id LIMIT ?"
	args = append(args, opts.Limit+1)
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("get manager books: %w", err)
	}
	defer rows.Close()
	result := make([]*appmodels.BookWithCategories, 0)
	booksByID := make(map[int64]*appmodels.BookWithCategories)
	args = []any{monasteryID}
	placeholders := make([]string, 0)
	for rows.Next() {
		var book models.Book
		if err := rows.Scan(
			&book.Id, &book.Name, &book.Description, &book.Price, &book.MonasteryId,
			&book.CreatedBy, &book.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan manager book: %w", err)
		}
		item := &appmodels.BookWithCategories{
			Book:       &book,
			Categories: make([]*models.Category, 0),
		}
		result = append(result, item)
		booksByID[book.Id] = item
		args = append(args, book.Id)
		placeholders = append(placeholders, "?")
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate manager books: %w", err)
	}
	if err := rows.Close(); err != nil {
		return nil, fmt.Errorf("close manager books: %w", err)
	}
	if len(result) == 0 {
		return result, nil
	}
	query = `
		SELECT cb.book_id, c.id, c.name, c.monastery_id, c.created_by, c.created_at
		FROM category_book cb
		JOIN book b ON b.id = cb.book_id
		JOIN category c ON c.id = cb.category_id AND c.monastery_id = b.monastery_id
		WHERE b.monastery_id = ? AND cb.book_id IN (` + strings.Join(placeholders, ",") + `)
		ORDER BY cb.book_id, c.id`
	rows, err = r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("get manager book categories: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var bookID int64
		var category models.Category
		if err := rows.Scan(
			&bookID, &category.Id, &category.Name, &category.MonasteryId,
			&category.CreatedBy, &category.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan manager book category: %w", err)
		}
		book := booksByID[bookID]
		book.Categories = append(book.Categories, &category)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate manager book categories: %w", err)
	}
	return result, nil
}

func (r *ManagerRepository) GetReadings(
	ctx context.Context,
	monasteryID int64,
	opts appmodels.ListOptions,
) ([]*models.Reading, error) {
	query := "SELECT " + readingColumns + ` FROM reading
		WHERE monastery_id = ? AND id > ? ORDER BY id LIMIT ?`

	rows, err := r.db.QueryContext(ctx, query, monasteryID, opts.AfterId, opts.Limit+1)
	if err != nil {
		return nil, fmt.Errorf("get manager readings: %w", err)
	}
	defer rows.Close()
	readings := make([]*models.Reading, 0)
	for rows.Next() {
		reading, err := scanReading(rows)
		if err != nil {
			return nil, fmt.Errorf("scan manager reading: %w", err)
		}
		readings = append(readings, reading)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate manager readings: %w", err)
	}
	return readings, nil
}

func (r *ManagerRepository) FindReadingById(ctx context.Context, monasteryID, readingID int64) (*models.Reading, error) {
	query := "SELECT " + readingColumns + " FROM reading WHERE id = ? AND monastery_id = ?"
	reading, err := scanReading(r.db.QueryRowContext(ctx, query, readingID, monasteryID))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperr.NewNotFound("reading.not_found", nil)
	}
	if err != nil {
		return nil, fmt.Errorf("find manager reading: %w", err)
	}
	return reading, nil
}

func (r *ManagerRepository) AssignReading(ctx context.Context, monasteryID, readingID, monkID int64, assignedAt time.Time) error {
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

func (r *ManagerRepository) GetMonks(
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
