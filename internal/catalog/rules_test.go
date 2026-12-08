package catalog

import "testing"

func TestGenreValues(t *testing.T) {
	cases := []struct {
		name  string
		genre Genre
		want  int
	}{
		{"Fiction", Fiction, 0},
		{"Science", Science, 1},
		{"History", History, 2},
		{"Tech", Tech, 3},
	}
	for _, c := range cases {
		if int(c.genre) != c.want {
			t.Errorf("%s = %d, want %d", c.name, c.genre, c.want)
		}
	}
}

func TestRuleConstants(t *testing.T) {
	cases := []struct {
		name      string
		got, want int
	}{
		{"MaxLoans", MaxLoans, 3},
		{"LoanDays", LoanDays, 14},
		{"FinePerDay", FinePerDay, 5000},
		{"MaxFine", MaxFine, 100000},
	}
	for _, c := range cases {
		if c.got != c.want {
			t.Errorf("%s = %d, want %d", c.name, c.got, c.want)
		}
	}
}
