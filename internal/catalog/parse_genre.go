package catalog

import (
	"errors"
	"fmt"
)

var ErrUnknownGenre = errors.New("unknown genre")

func ParseGenre(s string) (Genre, error) {
	for g := Fiction; g.Valid(); g++ {
		if g.String() == s {
			return g, nil
		}
	}
	return 0, fmt.Errorf("%w: %q", ErrUnknownGenre, s)
}
