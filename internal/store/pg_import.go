package store

import (
	"context"
	"fmt"

	"github.com/ductvh-3178/golib/internal/catalog"
)

// ImportBooks adds all the books or none, in one transaction with a prepared
// INSERT. The error is a *catalog.IndexError naming the first book refused.
func (s *PGStore) ImportBooks(ctx context.Context, books []catalog.Book) (int, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("import books: begin: %w", err)
	}
	defer tx.Rollback()
	stmt, err := tx.PrepareContext(ctx, insertBook)
	if err != nil {
		return 0, fmt.Errorf("import books: prepare: %w", err)
	}
	defer stmt.Close()
	for i, b := range books {
		args, err := bookArgs(b)
		if err != nil {
			return 0, &catalog.IndexError{Index: i, Err: err}
		}
		_, err = stmt.ExecContext(ctx, args...)
		if hasCode(err, uniqueViolation) {
			err = fmt.Errorf("%w (SQLSTATE %s)", catalog.ErrDuplicateISBN, uniqueViolation)
		}
		if err != nil {
			return 0, &catalog.IndexError{Index: i, Err: err}
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("import books: commit: %w", err)
	}
	return len(books), nil
}
