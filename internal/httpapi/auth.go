package httpapi

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

// APIKeyHeader carries the key that identifies a library member.
const APIKeyHeader = "X-API-Key"

type ctxKey int

const memberIDKey ctxKey = iota

// MemberID returns the member that requireKey authenticated for the request.
func MemberID(ctx context.Context) (int, bool) {
	id, ok := ctx.Value(memberIDKey).(int)
	return id, ok
}

// ParseAPIKeys reads comma-separated key=memberID pairs, such as
// "k-alice=1,k-bob=2". Keys are unique and member IDs positive. Errors name
// the entry by position so a key never ends up in a log.
func ParseAPIKeys(s string) (map[string]int, error) {
	keys := make(map[string]int)
	n := 0
	for pair := range strings.SplitSeq(s, ",") {
		n++
		key, idText, ok := strings.Cut(pair, "=")
		key = strings.TrimSpace(key)
		id, err := strconv.Atoi(strings.TrimSpace(idText))
		switch {
		case !ok || key == "":
			return nil, fmt.Errorf("API key entry %d: want key=memberID", n)
		case err != nil || id < 1:
			return nil, fmt.Errorf("API key entry %d: member ID must be a positive integer", n)
		}
		if _, dup := keys[key]; dup {
			return nil, fmt.Errorf("API key entry %d: key listed twice", n)
		}
		keys[key] = id
	}
	return keys, nil
}

// requireKey lets a request through only with a known key in APIKeyHeader,
// and puts the key's member ID in its context for MemberID.
func (a *API) requireKey(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id, ok := a.memberFor(r.Header.Get(APIKeyHeader))
		if !ok {
			unauthorized(w)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), memberIDKey, id)))
	})
}

func unauthorized(w http.ResponseWriter) {
	w.Header().Set("WWW-Authenticate", `APIKey header="`+APIKeyHeader+`"`)
	writeError(w, http.StatusUnauthorized, "missing or invalid API key")
}

// memberFor compares the SHA-256 of key with that of every known key in
// constant time. Digests all have one length, so the time taken does not tell
// a guess's length, how close it was or which key it matched.
func (a *API) memberFor(key string) (int, bool) {
	if key == "" {
		return 0, false
	}
	digest := sha256.Sum256([]byte(key))
	id, found := 0, false
	for known, member := range a.keys {
		if subtle.ConstantTimeCompare(digest[:], known[:]) == 1 {
			id, found = member, true
		}
	}
	return id, found
}
