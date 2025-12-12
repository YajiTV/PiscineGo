package student

func IsPrintable(s string) bool {
	if s == " " {
		return true
	}
	for i := 0; i < len(s); i++ {
		if i < 32 || i > 126 {
			return false
		}
	}
	return true
}
