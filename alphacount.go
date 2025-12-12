package student

func AlphaCount(s string) int {
	alpha := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	counter := 0
	rs := []rune(s)
	for j := 0; j < len(rs); j++ {
		for i := 0; i < len(alpha); i++ {
			if rs[j] == rune(alpha[i]) {
				counter++
			}
		}
	}
	return counter
}
