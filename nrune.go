package student

func NRune(s string, n int) rune {
	rs := []rune(s)
	if n <= 0 || n > len(rs) {
		return 0
	}
	return rs[n-1]
}
