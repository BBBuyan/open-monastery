package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"example.com/open-monastery/internal/app/abstractions"
	"example.com/open-monastery/internal/app/apperr"
	"example.com/open-monastery/internal/app/appmodels"
	"example.com/open-monastery/internal/domain/models"
)

type CategoryRepository struct {
	db *sql.DB
}

var _ abstractions.CategoryRepository = (*CategoryRepository)(nil)

func NewCategoryRepo(db *sql.DB) *CategoryRepository {
	return &CategoryRepository{db: db}
}

func (r *CategoryRepository) Delete(ctx context.Context, monasteryID, categoryID int64) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin delete category: %w", err)
	}
	defer tx.Rollback()

	var id int64
	err = tx.QueryRowContext(ctx,
		`SELECT id FROM category WHERE monastery_id = ? AND id = ? FOR UPDATE`,
		monasteryID, categoryID,
	).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return apperr.NewNotFound("category not found", nil)
	}
	if err != nil {
		return fmt.Errorf("find category to delete: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM category_book WHERE category_id = ?`, categoryID,
	); err != nil {
		return translateWriteError("delete category book assignments", err)
	}
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM category WHERE monastery_id = ? AND id = ?`, monasteryID, categoryID,
	); err != nil {
		return translateWriteError("delete category", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit delete category: %w", err)
	}
	return nil
}

func (r *CategoryRepository) GetBooksByCategoryId(
	ctx context.Context,
	monasteryID, categoryId int64,
	opts appmodels.ListOptions,
) ([]*models.Book, error) {
	query := `
	SELECT b.id, b.name, b.description, b.price, b.monastery_id, b.created_by, b.created_at
	FROM book b
		WHERE b.monastery_id = ? AND b.id > ? AND EXISTS (
			SELECT 1 FROM category_book cb
			JOIN category c ON c.id = cb.category_id AND c.monastery_id = b.monastery_id
			WHERE cb.book_id = b.id AND cb.category_id = ?
		)
	`

	args := []any{monasteryID, opts.AfterId, categoryId}
	if opts.Search != "" {
		query += ` AND (LOCATE(?, b.name) > 0 OR LOCATE(?, b.description) > 0)`
		args = append(args, opts.Search, opts.Search)
	}
	query += " ORDER BY b.id LIMIT ?"
	args = append(args, opts.Limit+1)
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("get books by category ID: %w", err)
	}
	defer rows.Close()

	books := make([]*models.Book, 0)
	for rows.Next() {
		var found models.Book
		if err := rows.Scan(
			&found.Id,
			&found.Name,
			&found.Description,
			&found.Price,
			&found.MonasteryId,
			&found.CreatedBy,
			&found.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan category book: %w", err)
		}
		books = append(books, &found)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate books by category ID: %w", err)
	}
	return books, nil
}

func (r *CategoryRepository) GetCategoryBooks(
	ctx context.Context,
	monasteryID int64,
) ([]*models.CategoryBook, error) {
	rows, err := r.db.QueryContext(
		ctx,
		`SELECT cb.id, cb.category_id, cb.book_id, cb.monastery_id, cb.created_by, cb.created_at FROM category_book cb
		JOIN category c ON c.id = cb.category_id
		JOIN book b ON b.id = cb.book_id AND b.monastery_id = c.monastery_id
		WHERE c.monastery_id = ? ORDER BY cb.id`,
		monasteryID,
	)
	if err != nil {
		return nil, fmt.Errorf("get category books: %w", err)
	}
	defer rows.Close()

	links := make([]*models.CategoryBook, 0)
	for rows.Next() {
		var link models.CategoryBook
		if err := rows.Scan(
			&link.Id,
			&link.CategoryId,
			&link.BookId,
			&link.MonasteryId,
			&link.CreatedBy,
			&link.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan category book: %w", err)
		}
		links = append(links, &link)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate category books: %w", err)
	}
	return links, nil
}

func (r *CategoryRepository) RemoveBook(
	ctx context.Context,
	monasteryID, categoryId, bookId int64,
) error {
	_, err := r.db.ExecContext(
		ctx,
		`DELETE cb FROM category_book cb
		WHERE cb.category_id = ? AND cb.book_id = ? AND cb.monastery_id = ?`,
		categoryId,
		bookId,
		monasteryID,
	)
	if err != nil {
		return translateWriteError("RemoveBook", err)
	}
	return nil
}

func (r *CategoryRepository) FindById(
	ctx context.Context,
	monasteryID, id int64,
) (*models.Category, error) {
	var found models.Category
	err := r.db.QueryRowContext(
		ctx,
		`SELECT id, name, monastery_id, created_by, created_at FROM category WHERE monastery_id = ? AND id = ?`,
		monasteryID,
		id,
	).Scan(&found.Id, &found.Name, &found.MonasteryId, &found.CreatedBy, &found.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperr.NewNotFound(
			"category not found",
			err,
		)
	}
	if err != nil {
		return nil, fmt.Errorf("find category: %w", err)
	}
	return &found, nil
}

func (r *CategoryRepository) GetAll(
	ctx context.Context,
	monasteryID int64,
) ([]*models.Category, error) {
	rows, err := r.db.QueryContext(
		ctx,
		`SELECT id, name, monastery_id, created_by, created_at FROM category WHERE monastery_id = ? ORDER BY id`,
		monasteryID,
	)
	if err != nil {
		return nil, fmt.Errorf("get categories: %w", err)
	}
	defer rows.Close()

	categories := make([]*models.Category, 0)
	for rows.Next() {
		var found models.Category
		if err := rows.Scan(&found.Id, &found.Name, &found.MonasteryId, &found.CreatedBy, &found.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan category: %w", err)
		}
		categories = append(categories, &found)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate categories: %w", err)
	}
	return categories, nil
}

func (r *CategoryRepository) Add(
	ctx context.Context,
	category *models.Category,
) error {
	result, err := r.db.ExecContext(
		ctx,
		`INSERT INTO category (name, monastery_id, created_by, created_at) VALUES (?, ?, ?, ?)`,
		category.Name,
		category.MonasteryId,
		category.CreatedBy,
		category.CreatedAt,
	)
	if err != nil {
		return translateWriteError("AddCategory", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("get inserted category ID: %w", err)
	}
	category.Id = id
	return nil
}

func (r *CategoryRepository) AddCategoryBook(
	ctx context.Context,
	categoryBook *models.CategoryBook,
) error {
	query := `
		INSERT INTO category_book (category_id, book_id, monastery_id, created_by, created_at)
		SELECT c.id, b.id, c.monastery_id, ?, ? FROM category c
		JOIN book b ON b.id = ? AND b.monastery_id = c.monastery_id
		WHERE c.id = ? AND c.monastery_id = ?
	`

	result, err := r.db.ExecContext(
		ctx,
		query,
		categoryBook.CreatedBy,
		categoryBook.CreatedAt,
		categoryBook.BookId,
		categoryBook.CategoryId,
		categoryBook.MonasteryId,
	)
	if err != nil {
		return translateWriteError("AddCategoryBook", err)
	}
	added, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get number of books added to category: %w", err)
	}
	if added == 0 {
		return apperr.NewNotFound("category or book not found", nil)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("get inserted category book ID: %w", err)
	}
	categoryBook.Id = id
	return nil
}
