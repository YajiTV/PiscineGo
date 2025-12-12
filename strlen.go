package student

func StrLen(s string) int {
	runes := []rune(s)
	for i := 0; i < len(runes); i++ {
		return len(runes)
	}
	return 0
}
