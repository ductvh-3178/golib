package httpapi

import (
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"net/http"
)

// decodeJSONv2 is decodeJSON built on encoding/json/v2, with the same
// Content-Type check, size limit and statuses (400, 413, 415). v2 itself
// matches member names case-sensitively, treats a duplicate name as a syntax
// error and reads the body to its end, so trailing data is a syntax error.
func decodeJSONv2(w http.ResponseWriter, r *http.Request, dst any) error {
	if err := requireJSON(r); err != nil {
		return err
	}
	err := jsonv2.UnmarshalRead(http.MaxBytesReader(w, r.Body, maxBodyBytes), dst, jsonv2.RejectUnknownMembers(true))
	if err == nil {
		return nil
	}
	var (
		tooBig    *http.MaxBytesError
		syntaxErr *jsontext.SyntacticError
		semErr    *jsonv2.SemanticError
	)
	switch {
	case errors.As(err, &tooBig):
		return &requestError{http.StatusRequestEntityTooLarge, fmt.Sprintf("body vượt quá %d byte", tooBig.Limit)}
	case errors.As(err, &syntaxErr) && errors.Is(err, io.ErrUnexpectedEOF) && syntaxErr.ByteOffset == 0:
		return &requestError{http.StatusBadRequest, "body rỗng"}
	case errors.As(err, &syntaxErr) && errors.Is(err, io.ErrUnexpectedEOF):
		return &requestError{http.StatusBadRequest, "JSON bị cắt cụt"}
	case errors.As(err, &syntaxErr):
		return &requestError{http.StatusBadRequest, fmt.Sprintf("JSON sai cú pháp sau byte %d: %v", syntaxErr.ByteOffset, syntaxErr.Err)}
	case errors.As(err, &semErr) && errors.Is(err, jsonv2.ErrUnknownName):
		return &requestError{http.StatusBadRequest, fmt.Sprintf("unknown field %q", semErr.JSONPointer.LastToken())}
	case errors.As(err, &semErr) && semErr.JSONPointer == "":
		return &requestError{http.StatusBadRequest, "body phải là một đối tượng JSON"}
	case errors.As(err, &semErr):
		return &requestError{http.StatusBadRequest, fmt.Sprintf("trường %q phải là %v", semErr.JSONPointer.LastToken(), semErr.GoType)}
	default:
		return &requestError{http.StatusBadRequest, "JSON không hợp lệ"}
	}
}
