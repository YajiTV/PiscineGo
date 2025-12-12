package student

import (
	"github.com/01-edu/z01"
)

func PrintComb() {
	for i := '0'; i <= '7'; i = i + 1 {
		for b := '0'; b <= '8'; b++ {
			for c := '0'; c <= '9'; c++ {
				if i < b && b < c {
					z01.PrintRune(i)
					z01.PrintRune(b)
					z01.PrintRune(c)
					if i == '7' && b == '8' && c == '9' {
						z01.PrintRune('\n')
					} else {
						z01.PrintRune(',')
						z01.PrintRune(' ')
					}
				}
			}
		}
	}
}
