package httpapi

import (
	"log/slog"
	"net/http"

	"github.com/ductvh-3178/golib/internal/store"
)

// TrustedAdminOrigin may send state-changing requests cross-origin.
const TrustedAdminOrigin = "https://admin.golib.example"

// ReloadFunc reloads the catalog and reports how many books it now holds.
type ReloadFunc func() (int, error)

// NewHandler is the whole API: NewMux plus POST /admin/reload when reload is
// not nil, behind cross-origin protection so a browser on another site cannot
// trigger non-safe requests. GET, HEAD and OPTIONS always pass.
func NewHandler(s store.Store, reload ReloadFunc) http.Handler {
	mux := NewMux(s)
	if reload != nil {
		mux.HandleFunc("POST /admin/reload", func(w http.ResponseWriter, r *http.Request) {
			n, err := reload()
			if err != nil {
				slog.Error("nạp lại catalog", "err", err)
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "không nạp lại được catalog"})
				return
			}
			writeJSON(w, http.StatusOK, map[string]int{"books": n})
		})
	}

	cop := http.NewCrossOriginProtection()
	if err := cop.AddTrustedOrigin(TrustedAdminOrigin); err != nil {
		panic(err)
	}
	return cop.Handler(mux)
}
