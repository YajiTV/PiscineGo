package student

func TrimAtoi(s string) int {
	nombref := 0
	isNegative := false // bool pour le signe
	hasDigits := false
	for i := 0; i < len(s); i++ {
		if s[i] >= '0' && s[i] <= '9' {
			digit := int(s[i] - '0')
			nombref = nombref*10 + digit
			hasDigits = true
		}
		if s[i] == '-' {
			if hasDigits == false { // si on n'a PAS encore trouvé de chiffres
				isNegative = true
			}
		}
	}
	if isNegative == true {
		return -nombref
	}
	if isNegative == false {
		return nombref
	}
	return nombref
}
