package httpapi

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/ductvh-3178/golib/internal/catalog"
)

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Error("ghi JSON", "err", err)
	}
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// writeFieldErrors answers 422 with what is wrong with each field.
func writeFieldErrors(w http.ResponseWriter, fields map[string]string) {
	writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"error": "dữ liệu không hợp lệ", "fields": fields})
}

// writeStoreError answers a store error with its status. Unknown errors are
// logged and answered with a bare 500 so internals do not leak.
func (a *API) writeStoreError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, catalog.ErrNotFound):
		writeError(w, http.StatusNotFound, "book not found")
	case errors.Is(err, catalog.ErrDuplicateISBN):
		writeError(w, http.StatusConflict, "isbn already exists")
	case errors.Is(err, catalog.ErrNoCopies):
		writeError(w, http.StatusConflict, "no copies available")
	case errors.Is(err, catalog.ErrLimitReached):
		writeError(w, http.StatusConflict, "loan limit reached")
	case errors.Is(err, catalog.ErrBookOnLoan):
		writeError(w, http.StatusConflict, "book has copies on loan")
	case errors.Is(err, catalog.ErrBookHasHistory):
		writeError(w, http.StatusConflict, "book has past loans")
	case errors.Is(err, catalog.ErrMemberNotFound):
		writeError(w, http.StatusNotFound, "member not found")
	default:
		a.logger.Error("store", "method", r.Method, "path", r.URL.Path, "err", err)
		writeError(w, http.StatusInternalServerError, "internal error")
	}
}
