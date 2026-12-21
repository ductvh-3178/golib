package httpapi

import (
	jsonv1 "encoding/json"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"errors"
	"testing"
	"time"
)

func TestV1vsV2(t *testing.T) {
	t.Run("khớp tên khoá: v1 không phân biệt hoa thường, v2 có", func(t *testing.T) {
		type book struct {
			ISBN string `json:"isbn"`
		}
		in := []byte(`{"ISBN":"9780134190440"}`)
		var v1, v2 book
		if err := jsonv1.Unmarshal(in, &v1); err != nil || v1.ISBN != "9780134190440" {
			t.Errorf("v1 = %+v, %v; want ISBN filled from \"ISBN\"", v1, err)
		}
		if err := jsonv2.Unmarshal(in, &v2); err != nil || v2.ISBN != "" {
			t.Errorf("v2 = %+v, %v; want \"ISBN\" ignored as a different name", v2, err)
		}
		if err := jsonv2.Unmarshal(in, &v2, jsonv2.RejectUnknownMembers(true)); !errors.Is(err, jsonv2.ErrUnknownName) {
			t.Errorf("v2 rejecting unknown members err = %v, want ErrUnknownName", err)
		}
	})

	t.Run("slice nil: v1 ra null, v2 ra mảng rỗng", func(t *testing.T) {
		v := struct {
			Tags []string `json:"tags"`
		}{}
		v1, _ := jsonv1.Marshal(v)
		v2, err := jsonv2.Marshal(v)
		if string(v1) != `{"tags":null}` || err != nil || string(v2) != `{"tags":[]}` {
			t.Errorf("v1 %s, v2 %s (%v); want null and []", v1, v2, err)
		}
	})

	t.Run("khoá trùng: v1 lấy giá trị sau, v2 báo lỗi cú pháp", func(t *testing.T) {
		in := []byte(`{"copies":1,"copies":2}`)
		var v1, v2 struct {
			Copies int `json:"copies"`
		}
		if err := jsonv1.Unmarshal(in, &v1); err != nil || v1.Copies != 2 {
			t.Errorf("v1 = %+v, %v; want the last value, 2", v1, err)
		}
		var syntaxErr *jsontext.SyntacticError
		if err := jsonv2.Unmarshal(in, &v2); !errors.As(err, &syntaxErr) {
			t.Errorf("v2 err = %v, want a *jsontext.SyntacticError for the duplicate name", err)
		}
	})

	t.Run("omitempty với số 0: v1 bỏ khoá, v2 giữ", func(t *testing.T) {
		v := struct {
			Year int `json:"year,omitempty"`
		}{}
		v1, _ := jsonv1.Marshal(v)
		v2, err := jsonv2.Marshal(v)
		if string(v1) != `{}` || err != nil || string(v2) != `{"year":0}` {
			t.Errorf("v1 %s, v2 %s (%v); want {} and {\"year\":0}: v2 omitempty only drops empty JSON values, use omitzero", v1, v2, err)
		}
	})

	t.Run("time.Duration: v1 ra số nano giây, v2 không có cách ghi mặc định", func(t *testing.T) {
		v := struct {
			Wait time.Duration `json:"wait"`
		}{1500 * time.Millisecond}
		v1, _ := jsonv1.Marshal(v)
		if string(v1) != `{"wait":1500000000}` {
			t.Errorf("v1 = %s, want nanoseconds", v1)
		}
		var semErr *jsonv2.SemanticError
		if _, err := jsonv2.Marshal(v); !errors.As(err, &semErr) {
			t.Errorf("v2 err = %v, want a *json.SemanticError: Duration has no default representation", err)
		}
		if v2, err := jsonv2.Marshal(v, jsonv1.FormatDurationAsNano(true)); err != nil || string(v2) != string(v1) {
			t.Errorf("v2 with FormatDurationAsNano = %s, %v; want %s", v2, err, v1)
		}
	})

	t.Run("v2 với DefaultOptionsV1 ra giống hệt v1", func(t *testing.T) {
		v := struct {
			ISBN string        `json:"isbn"`
			Year int           `json:"year,omitempty"`
			Tags []string      `json:"tags"`
			Wait time.Duration `json:"wait"`
			HTML string        `json:"html"`
		}{ISBN: "9780134190440", Wait: time.Second, HTML: "<b>&</b>"}
		v1, err1 := jsonv1.Marshal(v)
		v2, err2 := jsonv2.Marshal(v, jsonv1.DefaultOptionsV1())
		t.Logf("v1: %s", v1)
		t.Logf("v2: %s", v2)
		if err1 != nil || err2 != nil || string(v1) != string(v2) {
			t.Errorf("v1 %s (%v) != v2 with v1 options %s (%v)", v1, err1, v2, err2)
		}
	})
}
