package httpapi

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

// event is the envelope of POST /events. Data is decoded once Type says
// what it holds.
type event struct {
	Type string          `json:"type"`
	Data json.RawMessage `json:"data"`
}

type loanReturnedData struct {
	LoanID     int   `json:"loan_id"`
	ReturnedOn *Date `json:"returned_on"`
}

// fieldErrors is event data that breaks validation rules, by field.
type fieldErrors map[string]string

func (f fieldErrors) Error() string { return "dữ liệu không hợp lệ" }

// eventHandlers check an event's data and describe it. Events report what
// already happened elsewhere: the API acknowledges them and changes nothing.
var eventHandlers = map[string]func(data json.RawMessage) (string, error){
	"book.created": func(data json.RawMessage) (string, error) {
		var req createBookReq
		if err := decodeEventData(data, &req); err != nil {
			return "", err
		}
		if fields := req.validate(); len(fields) > 0 {
			return "", fieldErrors(fields)
		}
		return fmt.Sprintf("tạo sách %q", req.book().Title), nil
	},
	"loan.returned": func(data json.RawMessage) (string, error) {
		var d loanReturnedData
		if err := decodeEventData(data, &d); err != nil {
			return "", err
		}
		if d.LoanID < 1 {
			return "", fieldErrors{"loan_id": "phải là số nguyên dương"}
		}
		if d.ReturnedOn != nil {
			return fmt.Sprintf("trả phiếu %d ngày %s", d.LoanID, d.ReturnedOn.Format("2006-01-02")), nil
		}
		return fmt.Sprintf("trả phiếu %d", d.LoanID), nil
	},
}

// handleEvent answers 200 with a description of a known event, and 422 for
// an unknown type or data that does not fit it.
func (a *API) handleEvent(w http.ResponseWriter, r *http.Request) {
	var ev event
	if err := decodeJSON(w, r, &ev); err != nil {
		writeRequestError(w, err)
		return
	}
	handle, ok := eventHandlers[ev.Type]
	if !ok {
		writeError(w, http.StatusUnprocessableEntity, fmt.Sprintf("loại event lạ: %q", ev.Type))
		return
	}
	result, err := handle(ev.Data)
	var fields fieldErrors
	switch {
	case errors.As(err, &fields):
		writeFieldErrors(w, fields)
	case err != nil:
		writeError(w, http.StatusUnprocessableEntity, err.Error())
	default:
		writeJSON(w, http.StatusOK, map[string]string{"result": result})
	}
}

// decodeEventData decodes data strictly into dst, keeping a date error's own
// message and prefixing others with "data: ".
func decodeEventData(data json.RawMessage, dst any) error {
	if len(data) == 0 || string(data) == "null" {
		return errors.New("thiếu data")
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		var dateErr *dateFormatError
		if errors.As(err, &dateErr) {
			return dateErr
		}
		return errors.New("data: " + badJSON(err).msg)
	}
	return nil
}
