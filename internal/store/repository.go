// internal/memo/repository.go
package store

import (
	"Gono/internal/memo"
	"context"
	"database/sql"
	"errors"
	"fmt"

	_ "modernc.org/sqlite"
)

var ErrMemoNotFound = errors.New("memo not found")

type Repository interface {
	Save(ctx context.Context, memo memo.Memo) error
	List(ctx context.Context) ([]memo.Memo, error)
	FindByID(ctx context.Context, id string) (memo.Memo, error)
	Delete(ctx context.Context, id string) error
}

type SQLiteRepository struct {
	db *sql.DB
}

func NewSQLiteRepository(path string) (*SQLiteRepository, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open sqlite database: %w", err)
	}

	db.SetMaxOpenConns(1)

	repository := &SQLiteRepository{db: db}

	if err := repository.initialize(context.Background()); err != nil {
		db.Close()
		return nil, err
	}

	return repository, nil
}

func (r *SQLiteRepository) initialize(ctx context.Context) error {
	const query = `
		CREATE TABLE IF NOT EXISTS memos (
			id         INTEGER PRIMARY KEY AUTOINCREMENT,
			Title      TEXT NOT NULL,
			content    TEXT NOT NULL,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		);
	`

	if _, err := r.db.ExecContext(ctx, query); err != nil {
		return fmt.Errorf("create memos table: %w", err)
	}

	return nil
}

func (r *SQLiteRepository) Save(ctx context.Context, memo memo.Memo) error {
	const query = `
		INSERT INTO memos (Title, content, created_at, updated_at)
		VALUES (?, ?, ?, ?);
	`

	_, err := r.db.ExecContext(
		ctx,
		query,
		memo.Title,
		memo.Content,
		memo.CreatedAt,
		memo.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("save memo: %w", err)
	}

	return nil
}

func (r *SQLiteRepository) List(ctx context.Context) ([]memo.Memo, error) {

	const query = `
		SELECT id, Title, content, created_at, updated_at
		FROM memos
		ORDER BY created_at DESC, id DESC;
	`

	rows, err := r.db.QueryContext(ctx, query)

	if err != nil {
		return nil, fmt.Errorf("list memos: %w", err)
	}
	defer rows.Close()

	memos := make([]memo.Memo, 0)

	for rows.Next() {
		m, err := scanMemo(rows)
		if err != nil {
			return nil, err
		}

		memos = append(memos, m)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate memos: %w", err)
	}

	return memos, nil
}

func (r *SQLiteRepository) FindByID(
	ctx context.Context,
	id string,
) (memo.Memo, error) {
	const query = `
		SELECT id, Title, content, created_at, updated_at
		FROM memos
		WHERE id = ?;
	`

	m, err := scanMemo(r.db.QueryRowContext(ctx, query, id))
	if errors.Is(err, sql.ErrNoRows) {
		return memo.Memo{}, ErrMemoNotFound
	}
	if err != nil {
		return memo.Memo{}, err
	}

	return m, nil
}

func (r *SQLiteRepository) Delete(ctx context.Context, id string) error {
	const query = `DELETE FROM memos WHERE id = ?;`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete memo: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get affected rows: %w", err)
	}
	if affected == 0 {
		return ErrMemoNotFound
	}

	return nil
}

func (r *SQLiteRepository) Close() error {
	if err := r.db.Close(); err != nil {
		return fmt.Errorf("close sqlite database: %w", err)
	}

	return nil
}

type memoScanner interface {
	Scan(dest ...any) error
}

func scanMemo(scanner memoScanner) (memo.Memo, error) {
	var (
		m memo.Memo
	)

	if err := scanner.Scan(
		&m.ID,
		&m.Title,
		&m.Content,
		&m.CreatedAt,
		&m.UpdatedAt,
	); err != nil {
		return memo.Memo{}, err
	}
	/**
	parsedCreatedAt, err := time.Parse(time.RFC3339Nano, createdAt)
	if err != nil {
		return memo.Memo{}, fmt.Errorf("parse memo created_at: %w", err)
	}

	m.CreatedAt = parsedCreatedAt
	*/
	return m, nil
}
