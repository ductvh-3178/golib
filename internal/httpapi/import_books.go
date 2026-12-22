package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/ductvh-3178/golib/internal/catalog"
)

const (
	maxImportBytes = 50 << 20
	importTimeout  = 2 * time.Minute
)

// importError is a body POST /books/import refuses, with the status and, for
// a book that breaks the rules, its fields.
type importError struct {
	status int
	msg    string
	fields map[string]string
}

func (e *importError) Error() string { return e.msg }

// importBooks handles POST /books/import: a JSON array of up to 50 MiB of
// books shaped like POST /books, added all together or not at all.
func (a *API) importBooks(w http.ResponseWriter, r *http.Request) {
	if err := requireJSON(r); err != nil {
		writeRequestError(w, err)
		return
	}
	books, err := readBookArray(http.MaxBytesReader(w, r.Body, maxImportBytes))
	var ie *importError
	switch {
	case errors.As(err, &ie) && ie.fields != nil:
		writeJSON(w, ie.status, map[string]any{"error": ie.msg, "fields": ie.fields})
		return
	case errors.As(err, &ie):
		writeError(w, ie.status, ie.msg)
		return
	}
	// Storing a big batch outlasts the server's WriteTimeout, which would drop
	// the connection after the books are in.
	if err := http.NewResponseController(w).SetWriteDeadline(time.Now().Add(importTimeout)); err != nil && !errors.Is(err, http.ErrNotSupported) {
		a.logger.Warn("gia hạn ghi", "err", err)
	}
	ctx, cancel := context.WithTimeout(r.Context(), importTimeout-5*time.Second)
	defer cancel()
	n, err := a.store.ImportBooks(ctx, books)
	var idx *catalog.IndexError
	switch {
	case errors.As(err, &idx) && errors.Is(err, catalog.ErrDuplicateISBN):
		writeError(w, http.StatusBadRequest, fmt.Sprintf("sách thứ %d: %v", idx.Index, idx.Err))
	case err != nil:
		a.writeStoreError(w, r, err)
	default:
		writeJSON(w, http.StatusOK, map[string]int{"imported": n})
	}
}

// readBookArray decodes a JSON array one element at a time with Token, More
// and Decode, so only one element's text is held at once, and checks each.
// Errors are *importError and name the element, counted from 0.
func readBookArray(body io.Reader) ([]catalog.Book, error) {
	dec := json.NewDecoder(body)
	dec.DisallowUnknownFields()
	if tok, err := dec.Token(); err != nil || tok != json.Delim('[') {
		return nil, arrayError(err, "body phải là một mảng JSON")
	}
	var books []catalog.Book
	for i := 0; dec.More(); i++ {
		var req createBookReq
		if err := dec.Decode(&req); err != nil {
			re := badJSON(err)
			if re.status != http.StatusBadRequest {
				return nil, &importError{status: re.status, msg: re.msg}
			}
			return nil, &importError{status: http.StatusBadRequest, msg: fmt.Sprintf("phần tử %d: %s", i, re.msg)}
		}
		if fields := req.validate(); len(fields) > 0 {
			return nil, &importError{status: http.StatusUnprocessableEntity, msg: fmt.Sprintf("phần tử %d: dữ liệu không hợp lệ", i), fields: fields}
		}
		books = append(books, req.book())
	}
	if _, err := dec.Token(); err != nil {
		return nil, arrayError(err, "mảng JSON chưa đóng")
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return nil, arrayError(err, "body chỉ được chứa một mảng JSON")
	}
	return books, nil
}

// arrayError reports a problem outside the elements: a too-big body as 413,
// anything else as 400 with msg.
func arrayError(err error, msg string) *importError {
	if err != nil {
		if re := badJSON(err); re.status == http.StatusRequestEntityTooLarge {
			return &importError{status: re.status, msg: re.msg}
		}
	}
	return &importError{status: http.StatusBadRequest, msg: msg}
}
