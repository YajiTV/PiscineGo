package student

func ToUpper(s string) string {
	res := ""
	for _, v := range s {
		if v >= 'a' && v <= 'z' {
			v = v - ('a' - 'A')
		}
		res += string(v)
	}
	return res
}
