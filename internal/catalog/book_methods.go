package catalog

import "fmt"

func (g Genre) Valid() bool { return g >= Fiction && g <= Tech }

func (b Book) IsAvailable() bool { return b.Available > 0 }

func (b Book) Label() string { return fmt.Sprintf("%s (%d)", b.Title, b.Year) }

func (b Book) String() string {
	return fmt.Sprintf("#%d %s [%v] %d/%d", b.ID, b.Label(), b.Genre, b.Available, b.Copies)
}

func (b *Book) Borrow() bool { return Borrow(&b.Available) }

func (b *Book) Return() { Return(&b.Available, b.Copies) }
