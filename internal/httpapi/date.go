package httpapi

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/ductvh-3178/golib/internal/catalog"
)

// Date is a calendar day in Vietnam, written in JSON as "YYYY-MM-DD".
type Date struct{ time.Time }

// dateFormatError is a JSON value that is not a YYYY-MM-DD day.
type dateFormatError struct{ value string }

func (e *dateFormatError) Error() string {
	return fmt.Sprintf("ngày %s không đúng dạng YYYY-MM-DD", e.value)
}

func (d Date) MarshalJSON() ([]byte, error) {
	return json.Marshal(d.In(catalog.VN).Format(time.DateOnly))
}

// UnmarshalJSON reads a "YYYY-MM-DD" string as midnight in Vietnam. null
// leaves d unchanged, as for other JSON types.
func (d *Date) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil
	}
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return &dateFormatError{string(b)}
	}
	t, err := time.ParseInLocation(time.DateOnly, s, catalog.VN)
	if err != nil {
		return &dateFormatError{fmt.Sprintf("%q", s)}
	}
	d.Time = t
	return nil
}
