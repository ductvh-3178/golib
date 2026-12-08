package store

type Repo[K comparable, V any] struct {
	items map[K]V
}

func NewRepo[K comparable, V any]() *Repo[K, V] {
	return &Repo[K, V]{items: make(map[K]V)}
}

func (r *Repo[K, V]) Put(key K, value V) {
	r.items[key] = value
}

func (r *Repo[K, V]) Get(key K) (V, bool) {
	v, ok := r.items[key]
	return v, ok
}

func (r *Repo[K, V]) Delete(key K) {
	delete(r.items, key)
}

func (r *Repo[K, V]) Len() int {
	return len(r.items)
}
