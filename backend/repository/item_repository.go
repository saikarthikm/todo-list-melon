package repository

import (
	"context"
	"database/sql"
	"errors"

	"backend/models"
)

var ErrInvalidReorder = errors.New("invalid reorder request")

type ItemRepository struct {
	db *sql.DB
}

func NewItemRepository(db *sql.DB) *ItemRepository {
	return &ItemRepository{
		db: db,
	}
}

// CREATE
func (repo *ItemRepository) Create(content string) (models.Item, error) {
	var item models.Item

	ctx := context.Background()

	tx, err := repo.db.BeginTx(ctx, nil)
	if err != nil {
		return item, err
	}
	defer tx.Rollback()

	// Prevent simultaneous requests from generating the same position.
	_, err = tx.ExecContext(ctx, "LOCK TABLE notes IN EXCLUSIVE MODE")
	if err != nil {
		return item, err
	}

	var maxPos int

	err = tx.QueryRowContext(
		ctx,
		"SELECT COALESCE(MAX(position), 0) FROM notes",
	).Scan(&maxPos)

	if err != nil {
		return item, err
	}

	item.Position = maxPos + 1
	item.Content = content

	err = tx.QueryRowContext(
		ctx,
		"INSERT INTO notes (content, position) VALUES ($1, $2) RETURNING id",
		item.Content,
		item.Position,
	).Scan(&item.ID)

	if err != nil {
		return item, err
	}

	if err := tx.Commit(); err != nil {
		return item, err
	}

	return item, nil
}

// READ ALL
func (repo *ItemRepository) GetAll() ([]models.Item, error) {
	rows, err := repo.db.Query(
		"SELECT id, content, position FROM notes ORDER BY position ASC",
	)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]models.Item, 0)

	for rows.Next() {
		var item models.Item

		err := rows.Scan(
			&item.ID,
			&item.Content,
			&item.Position,
		)

		if err != nil {
			return nil, err
		}

		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return items, nil
}

// UPDATE
func (repo *ItemRepository) Update(id int, content string) (models.Item, error) {
	var item models.Item

	err := repo.db.QueryRow(
		"UPDATE notes SET content = $1 WHERE id = $2 RETURNING id, content, position",
		content,
		id,
	).Scan(
		&item.ID,
		&item.Content,
		&item.Position,
	)

	return item, err
}

// DELETE
func (repo *ItemRepository) Delete(id int) error {
	result, err := repo.db.Exec(
		"DELETE FROM notes WHERE id = $1",
		id,
	)

	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}

// REORDER
func (repo *ItemRepository) Reorder(ids []int) error {
	ctx := context.Background()

	tx, err := repo.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Lock the table to prevent simultaneous reorder operations.
	_, err = tx.ExecContext(ctx, "LOCK TABLE notes IN EXCLUSIVE MODE")
	if err != nil {
		return err
	}

	// Get all current IDs from the database.
	rows, err := tx.QueryContext(ctx, "SELECT id FROM notes")
	if err != nil {
		return err
	}

	existingIDs := make(map[int]bool)

	for rows.Next() {
		var id int

		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return err
		}

		existingIDs[id] = true
	}

	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}

	rows.Close()

	// Validate that the request contains every item exactly once.
	if len(ids) != len(existingIDs) {
		return ErrInvalidReorder
	}

	seenIDs := make(map[int]bool)

	for _, id := range ids {
		if !existingIDs[id] {
			return ErrInvalidReorder
		}

		if seenIDs[id] {
			return ErrInvalidReorder
		}

		seenIDs[id] = true
	}

	// Assign positions starting from 1.
	for index, id := range ids {
		position := index + 1

		_, err := tx.ExecContext(
			ctx,
			"UPDATE notes SET position = $1 WHERE id = $2",
			position,
			id,
		)

		if err != nil {
			return err
		}
	}

	return tx.Commit()
}