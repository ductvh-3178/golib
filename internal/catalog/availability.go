package catalog

func Borrow(available *int) bool {
	if available == nil || *available <= 0 {
		return false
	}
	*available--
	return true
}

func Return(available *int, copies int) {
	if available == nil || *available >= copies {
		return
	}
	*available++
}
