package catalog

import (
	"encoding"
	"fmt"
)

var (
	_ encoding.TextMarshaler   = Genre(0)
	_ encoding.TextUnmarshaler = (*Genre)(nil)
)

var genreText = [...]string{Fiction: "fiction", Science: "science", History: "history", Tech: "tech"}

// MarshalText writes the genre as fiction, science, history or tech, which is
// how it appears in JSON.
func (g Genre) MarshalText() ([]byte, error) {
	if !g.Valid() {
		return nil, fmt.Errorf("%w: %d", ErrUnknownGenre, int(g))
	}
	return []byte(genreText[g]), nil
}

// UnmarshalText accepts exactly the names MarshalText writes.
func (g *Genre) UnmarshalText(text []byte) error {
	for candidate, name := range genreText {
		if string(text) == name {
			*g = Genre(candidate)
			return nil
		}
	}
	return fmt.Errorf("%w: %q, want fiction, science, history or tech", ErrUnknownGenre, text)
}
