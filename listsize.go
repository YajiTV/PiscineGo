package student

func ListSize(l *List) int {
	if l.Head == nil {
		return 0
	}
	counter := 0
	current := l.Head
	for current != nil {
		counter++
		current = current.Next
	}
	return counter
}
