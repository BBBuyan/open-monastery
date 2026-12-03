package db

import "example.com/open-monastery/internal/domain/models"

const readingColumns = "id, book_id, monk_id, customer_id, status, created_at, assigned_at, monastery_id"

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
