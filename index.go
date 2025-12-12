package student

func Index(s string, toFind string) int {
	lenF := len(toFind)
	lenS := len(s)
	if toFind == "" {
		return 0
	}
	if len(s) < len(toFind) {
		return -1
	}
	for i := 0; i <= lenS-lenF; i++ {
		if s[i:i+lenF] == toFind {
			return i
		}
	}
	return -1
}
