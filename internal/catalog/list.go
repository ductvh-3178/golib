package catalog

type List[E any] []E

func (l List[E]) Map[F any](f func(E) F) List[F] {
	return Map(l, f)
}

func (l List[E]) Filter(keep func(E) bool) List[E] {
	return Filter(l, keep)
}

type VND int

type Number interface {
	~int | ~int64 | ~float64
}

func Sum[T Number](values ...T) T {
	var total T
	for _, v := range values {
		total += v
	}
	return total
}
