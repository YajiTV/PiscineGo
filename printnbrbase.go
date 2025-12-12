package student

import "github.com/01-edu/z01"

func PrintNbrBase(nbr int, base string) {
	if len(base) < 2 {
		z01.PrintRune('N')
		z01.PrintRune('V')
		return
	}
	for i := 0; i < len(base); i++ {
		for j := i + 1; j < len(base); j++ {
			if base[i] == base[j] {
				z01.PrintRune('N')
				z01.PrintRune('V')
				return
			}
		}
	}
	for i := 0; i < len(base); i++ {
		if base[i] == '+' || base[i] == '-' {
			z01.PrintRune('N')
			z01.PrintRune('V')
			return
		}
	}
	if nbr == 0 {
		z01.PrintRune(rune(base[0]))
		return
	}
	isNegative := false
	var unbrNbr uint
	if nbr < 0 {
		isNegative = true
		unbrNbr = uint(-nbr)
	} else {
		unbrNbr = uint(nbr)
	}
	result := ""
	baseLen := uint(len(base))
	for unbrNbr != 0 {
		reste := unbrNbr % baseLen
		caractere := base[reste]
		result = string(caractere) + result
		unbrNbr = unbrNbr / baseLen
	}
	if isNegative {
		z01.PrintRune('-')
	}
	for i := 0; i < len(result); i++ {
		z01.PrintRune(rune(result[i]))
	}
}
