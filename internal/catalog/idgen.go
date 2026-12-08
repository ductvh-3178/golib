package catalog

func NewIDGen(start int) func() int {
	next := start
	return func() int {
		id := next
		next++
		return id
	}
}
