package catalog

import (
	"errors"
	"testing"
)

func TestParseGenre(t *testing.T) {
	for g := Fiction; g <= Tech; g++ {
		if got, err := ParseGenre(g.String()); err != nil || got != g {
			t.Errorf("ParseGenre(%q) = %v, %v; want %v", g.String(), got, err, g)
		}
	}
	for _, s := range []string{"", "tech", "Genre(9)", "Cooking"} {
		if g, err := ParseGenre(s); !errors.Is(err, ErrUnknownGenre) {
			t.Errorf("ParseGenre(%q) = %v, %v; want ErrUnknownGenre", s, g, err)
		}
	}
}
