package student

func IterativeFactorial(nb int) int {
	if nb == 0 {
		return 1
	}
	if nb < 0 || nb > 20 {
		return 0
	} else {
		for i := nb - 1; i > 0; i-- {
			nb = nb * i
		}
	}
	return nb
}
