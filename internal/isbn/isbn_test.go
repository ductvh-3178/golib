package isbn

import "testing"

func TestValid(t *testing.T) {
	tests := []struct {
		in   string
		want bool
	}{
		{"9780134190440", true},
		{"0000000000000", true},
		{"", false},
		{"978013419044", false},
		{"97801341904401", false},
		{"978-0134190440", false},
		{"978013419044X", false},
		{" 978013419044", false},
		{"978013419044٠", false},
	}
	for _, tt := range tests {
		if got := Valid(tt.in); got != tt.want {
			t.Errorf("Valid(%q) = %v, want %v", tt.in, got, tt.want)
		}
	}
}
