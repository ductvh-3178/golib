// Package httpapi serves the GoLib catalog as a JSON HTTP API.
package httpapi

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/ductvh-3178/golib/internal/store"
)

const slowDelay = 3 * time.Second

type bookJSON struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Author    string `json:"author"`
	Available int    `json:"available"`
}

// NewMux routes the API. Method patterns make the mux answer other methods
// with 405 and an Allow header.
func NewMux(s store.Store) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /books", func(w http.ResponseWriter, r *http.Request) {
		books := s.List()
		out := make([]bookJSON, len(books))
		for i, b := range books {
			out[i] = bookJSON{ID: b.ID, Title: b.Title, Author: b.Author, Available: b.Available}
		}
		writeJSON(w, http.StatusOK, out)
	})
	mux.HandleFunc("GET /debug/slow", func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(slowDelay):
			writeJSON(w, http.StatusOK, map[string]string{"status": "done"})
		case <-r.Context().Done():
		}
	})
	return mux
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Error("ghi JSON", "err", err)
	}
}
