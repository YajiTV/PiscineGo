package student

func IsNumeric(s string) bool {
	if s == " " {
		return true
	}
	for _, i := range s {
		if i < '0' || i > '9' {
			return false
		}
	}
	return true
}
