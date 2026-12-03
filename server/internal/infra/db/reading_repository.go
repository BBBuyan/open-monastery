package db

import (
	"context"
	"database/sql"
	"fmt"

	"example.com/open-monastery/internal/app/abstractions"
	"example.com/open-monastery/internal/app/apperr"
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
