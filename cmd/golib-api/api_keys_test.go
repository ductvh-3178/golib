package main

import (
	"bytes"
	"log/slog"
	"maps"
	"os"
	"strings"
	"testing"
)

func TestAPIKeys(t *testing.T) {
	cases := []struct {
		name     string
		env      *string
		want     map[string]int
		wantErr  bool
		wantWarn bool
	}{
		{"chưa đặt thì dùng khoá mẫu", nil, map[string]int{"k-alice": 1, "k-bob": 2}, false, true},
		{"đặt thì chỉ dùng khoá đó", ptr("k-carol=3"), map[string]int{"k-carol": 3}, false, false},
		{"đặt rỗng là lỗi, không rơi về khoá mẫu", ptr(""), nil, true, false},
		{"sai định dạng là lỗi", ptr("k-carol"), nil, true, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv(keysEnv, "")
			if tc.env == nil {
				os.Unsetenv(keysEnv)
			} else {
				os.Setenv(keysEnv, *tc.env)
			}
			var log bytes.Buffer
			got, err := apiKeys(slog.New(slog.NewTextHandler(&log, nil)))
			if (err != nil) != tc.wantErr || !maps.Equal(got, tc.want) {
				t.Errorf("apiKeys = %v, %v; want %v, error %v", got, err, tc.want, tc.wantErr)
			}
			if warned := strings.Contains(log.String(), "level=WARN"); warned != tc.wantWarn {
				t.Errorf("warned = %v, want %v; log: %s", warned, tc.wantWarn, log.String())
			}
		})
	}
}

func ptr(s string) *string { return &s }
