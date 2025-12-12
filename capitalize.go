package student

func Capitalize(s string) string {
	result := ""
	isStartOfWord := true

	for i := 0; i < len(s); i++ {
		c := s[i]

		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') {
			if isStartOfWord {
				// Si c'est une lettre minuscule -> majuscule
				if c >= 'a' && c <= 'z' {
					c = c - 32
				}
				isStartOfWord = false
			} else {
				// Si c'est une lettre majuscule -> minuscule
				if c >= 'A' && c <= 'Z' {
					c = c + 32
				}
			}
		} else {
			isStartOfWord = true
		}
		result += string(c)
	}

	return result
}
