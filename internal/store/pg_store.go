package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/ductvh-3178/golib/internal/catalog"
)

// SQLSTATE codes PGStore turns into catalog errors.
const (
	uniqueViolation     = "23505"
	foreignKeyViolation = "23503"
)

const (
	bookColumns = "id, isbn, title, author, year, genre, copies, available"
	insertBook  = `INSERT INTO books (isbn, title, author, year, genre, copies, available)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`
)

// PGStore keeps books and loans in PostgreSQL, in the tables of
// migrations/001_init.sql. It reports the same catalog errors as MemoryLibrary.
type PGStore struct {
	db *sql.DB
}

func NewPGStore(db *sql.DB) *PGStore { return &PGStore{db: db} }

func (s *PGStore) Ping(ctx context.Context) error { return s.db.PingContext(ctx) }

func hasCode(err error, code string) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == code
}

func scanBook(scan func(dest ...any) error) (catalog.Book, error) {
	var b catalog.Book
	var genre string
	var year sql.Null[int]
	if err := scan(&b.ID, &b.ISBN, &b.Title, &b.Author, &year, &genre, &b.Copies, &b.Available); err != nil {
		return catalog.Book{}, err
	}
	b.Year = year.V
	if err := b.Genre.UnmarshalText([]byte(genre)); err != nil {
		return catalog.Book{}, err
	}
	return b, nil
}

// bookArgs are the parameters of insertBook. Year 0 means unknown, stored as NULL.
func bookArgs(b catalog.Book) ([]any, error) {
	genre, err := b.Genre.MarshalText()
	if err != nil {
		return nil, err
	}
	year := sql.Null[int]{V: b.Year, Valid: b.Year != 0}
	return []any{b.ISBN, b.Title, b.Author, year, string(genre), b.Copies, b.Available}, nil
}

// CreateBook stores b under a new ID. ISBNs are unique.
func (s *PGStore) CreateBook(ctx context.Context, b catalog.Book) (catalog.Book, error) {
	args, err := bookArgs(b)
	if err != nil {
		return catalog.Book{}, err
	}
	err = s.db.QueryRowContext(ctx, insertBook+` RETURNING id`, args...).Scan(&b.ID)
	if hasCode(err, uniqueViolation) {
		return catalog.Book{}, catalog.ErrDuplicateISBN
	}
	if err != nil {
		return catalog.Book{}, fmt.Errorf("insert book: %w", err)
	}
	return b, nil
}

func (s *PGStore) GetBook(ctx context.Context, id int) (catalog.Book, error) {
	b, err := scanBook(s.db.QueryRowContext(ctx, `SELECT `+bookColumns+` FROM books WHERE id = $1`, id).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return catalog.Book{}, catalog.ErrNotFound
	}
	if err != nil {
		return catalog.Book{}, fmt.Errorf("get book %d: %w", id, err)
	}
	return b, nil
}

func (s *PGStore) ListBooks(ctx context.Context) ([]catalog.Book, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+bookColumns+` FROM books ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("list books: %w", err)
	}
	defer rows.Close()
	var books []catalog.Book
	for rows.Next() {
		b, err := scanBook(rows.Scan)
		if err != nil {
			return nil, fmt.Errorf("list books: %w", err)
		}
		books = append(books, b)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list books: %w", err)
	}
	return books, nil
}

// DeleteBook removes a book none of whose copies is on loan. A book with
// returned loans stays too, as their history refers to it.
func (s *PGStore) DeleteBook(ctx context.Context, id int) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM books WHERE id = $1 AND available = copies`, id)
	if hasCode(err, foreignKeyViolation) {
		return catalog.ErrBookHasHistory
	}
	if err != nil {
		return fmt.Errorf("delete book %d: %w", id, err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete book %d: %w", id, err)
	}
	if n == 1 {
		return nil
	}
	if _, err := s.GetBook(ctx, id); err != nil {
		return err
	}
	return catalog.ErrBookOnLoan
}
