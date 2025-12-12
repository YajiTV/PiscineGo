package student

func ToLower(s string) string {
	res := ""
	for v := 0; v < len(s); v++ {
		if v >= 'A' && v <= 'Z' {
			v = v - ('A' - 'a')
		}
		res += string(v)
	}
	return res
}
