package student

import "github.com/01-edu/z01"

func PrintNbrInOrder(n int) {
	if n == 0 {
		z01.PrintRune('0')
		return
	}
	res := []int{}
	for n > 0 {
		nb := n % 10
		n = n / 10
		res = append(res, nb)
	}
	for i := 0; i < len(res); i++ {
		for j := i + 1; j < len(res); j++ {
			if res[j] < res[i] {
				res[i], res[j] = res[j], res[i]
			}
		}
	}
	for i := 0; i < len(res); i++ {
		z01.PrintRune(rune(res[i] + 48))
	}
}
