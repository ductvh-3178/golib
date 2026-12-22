package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/ductvh-3178/golib/internal/catalog"
)

// Borrow lends one copy of the book to the member at the given time, due
// catalog.DueDate(at), in one transaction: a refused loan changes nothing.
func (s *PGStore) Borrow(ctx context.Context, bookID, memberID int, at time.Time) (catalog.Loan, error) {
	refuse := func(err error) (catalog.Loan, error) {
		return catalog.Loan{}, &catalog.LoanError{Op: "borrow", MemberID: memberID, BookID: bookID, Err: err}
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return refuse(fmt.Errorf("begin: %w", err))
	}
	defer tx.Rollback()

	// Locking only the book would let one member borrow two different books at
	// once and pass the limit twice. Every Borrow locks member, then book.
	var id int
	err = tx.QueryRowContext(ctx, `SELECT id FROM members WHERE id = $1 FOR UPDATE`, memberID).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return refuse(catalog.ErrMemberNotFound)
	}
	if err != nil {
		return refuse(fmt.Errorf("lock member: %w", err))
	}
	err = tx.QueryRowContext(ctx, `SELECT id FROM books WHERE id = $1 FOR UPDATE`, bookID).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return refuse(catalog.ErrNotFound)
	}
	if err != nil {
		return refuse(fmt.Errorf("lock book: %w", err))
	}

	var open int
	err = tx.QueryRowContext(ctx, `SELECT count(*) FROM loans WHERE member_id = $1 AND returned_at IS NULL`, memberID).Scan(&open)
	if err != nil {
		return refuse(fmt.Errorf("count open loans: %w", err))
	}
	if open >= catalog.MaxLoans {
		return refuse(catalog.ErrLimitReached)
	}

	res, err := tx.ExecContext(ctx, `UPDATE books SET available = available - 1 WHERE id = $1 AND available > 0`, bookID)
	if err != nil {
		return refuse(fmt.Errorf("take copy: %w", err))
	}
	n, err := res.RowsAffected()
	if err != nil {
		return refuse(fmt.Errorf("take copy: %w", err))
	}
	if n == 0 {
		return refuse(catalog.ErrNoCopies)
	}

	// timestamptz keeps microseconds; the loan returned must equal the one stored.
	at = at.Truncate(time.Microsecond)
	loan := catalog.Loan{BookID: bookID, MemberID: memberID, BorrowedAt: at, DueAt: catalog.DueDate(at)}
	err = tx.QueryRowContext(ctx,
		`INSERT INTO loans (book_id, member_id, borrowed_at, due_at) VALUES ($1, $2, $3, $4) RETURNING id`,
		loan.BookID, loan.MemberID, loan.BorrowedAt, loan.DueAt).Scan(&loan.ID)
	if err != nil {
		return refuse(fmt.Errorf("insert loan: %w", err))
	}
	if err := tx.Commit(); err != nil {
		return refuse(fmt.Errorf("commit: %w", err))
	}
	return loan, nil
}
