package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"strings"
)

const maxBodyBytes = 1 << 20

// requestError is a body the API will not read, with the status to answer.
type requestError struct {
	status int
	msg    string
}

func (e *requestError) Error() string { return e.msg }

// decodeJSON reads exactly one JSON object of at most maxBodyBytes into dst
// from a request sent as application/json, rejecting fields dst lacks. Its
// errors are *requestError, for writeRequestError.
func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	if err := requireJSON(r); err != nil {
		return err
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return badJSON(err)
	}
	var tooBig *http.MaxBytesError
	switch err := dec.Decode(&struct{}{}); {
	case errors.Is(err, io.EOF):
		return nil
	case errors.As(err, &tooBig):
		return badJSON(err)
	default:
		return &requestError{http.StatusBadRequest, "body chỉ được chứa một đối tượng JSON"}
	}
}

func requireJSON(r *http.Request) error {
	if mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || mediaType != "application/json" {
		return &requestError{http.StatusUnsupportedMediaType, "Content-Type phải là application/json"}
	}
	return nil
}

// badJSON says what is wrong with a body json.Decoder refused.
func badJSON(err error) *requestError {
	var (
		syntaxErr *json.SyntaxError
		typeErr   *json.UnmarshalTypeError
		tooBig    *http.MaxBytesError
	)
	switch {
	case errors.As(err, &tooBig):
		return &requestError{http.StatusRequestEntityTooLarge, fmt.Sprintf("body vượt quá %d byte", tooBig.Limit)}
	case errors.As(err, &syntaxErr):
		return &requestError{http.StatusBadRequest, fmt.Sprintf("JSON sai cú pháp ở byte %d", syntaxErr.Offset)}
	case errors.Is(err, io.ErrUnexpectedEOF):
		return &requestError{http.StatusBadRequest, "JSON bị cắt cụt"}
	case errors.Is(err, io.EOF):
		return &requestError{http.StatusBadRequest, "body rỗng"}
	case errors.As(err, &typeErr) && typeErr.Field == "":
		return &requestError{http.StatusBadRequest, "body phải là một đối tượng JSON"}
	case errors.As(err, &typeErr):
		return &requestError{http.StatusBadRequest, fmt.Sprintf("trường %q phải là %s", typeErr.Field, typeErr.Type)}
	// encoding/json has no error type for an unknown field, only this text.
	case strings.HasPrefix(err.Error(), "json: unknown field "):
		return &requestError{http.StatusBadRequest, strings.TrimPrefix(err.Error(), "json: ")}
	default:
		return &requestError{http.StatusBadRequest, "JSON không hợp lệ"}
	}
}

func writeRequestError(w http.ResponseWriter, err error) {
	var re *requestError
	if !errors.As(err, &re) {
		re = &requestError{http.StatusBadRequest, "JSON không hợp lệ"}
	}
	writeError(w, re.status, re.msg)
}
