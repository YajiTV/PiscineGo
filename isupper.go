package student

func IsUpper(s string) bool {
	for i := 0; i < len(s); i++ {
		if i < 'A' || i > 'Z' {
			return false
		}
	}
	return true
}
