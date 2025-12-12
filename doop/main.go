package main

import "os"

func printInt(n int64) {
	if n == 0 {
		os.Stdout.Write([]byte{'0', '\n'})
		return
	}
	var neg bool
	if n < 0 {
		neg = true
		n = -n
	}
	var buf [20]byte
	i := 20
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	os.Stdout.Write(buf[i:])
	os.Stdout.Write([]byte{'\n'})
}

func parseInt(s string) (int64, bool) {
	if s == "" {
		return 0, false
	}
	var neg bool
	i := 0
	if s[0] == '-' {
		neg = true
		i++
	} else if s[0] == '+' {
		i++
	}
	var n int64
	for ; i < len(s); i++ {
		c := s[i]
		if c < '0' || c > '9' {
			return 0, false
		}
		d := int64(c - '0')
		if neg {
			if n < -9223372036854775808+d {
				return 0, false
			}
			n = n*10 - d
		} else {
			if n > 9223372036854775807-d {
				return 0, false
			}
			n = n*10 + d
		}
	}
	return n, true
}

func doop(a int64, op string, b int64) {
	switch op {
	case "+":
		if (b > 0 && a > 9223372036854775807-b) || (b < 0 && a < -9223372036854775808-b) {
			return
		}
		printInt(a + b)
	case "-":
		if (b < 0 && a > 9223372036854775807+b) || (b > 0 && a < -9223372036854775808+b) {
			return
		}
		printInt(a - b)
	case "*":
		if a > 0 && b > 0 && a > 9223372036854775807/b {
			return
		}
		if a > 0 && b < 0 && b < -9223372036854775808/a {
			return
		}
		if a < 0 && b > 0 && a < -9223372036854775808/b {
			return
		}
		if a < 0 && b < 0 && a < 9223372036854775807/b {
			return
		}
		printInt(a * b)
	case "/":
		if b == 0 {
			os.Stdout.Write([]byte("No division by 0\n"))
			return
		}
		printInt(a / b)
	case "%":
		if b == 0 {
			os.Stdout.Write([]byte("No modulo by 0\n"))
			return
		}
		printInt(a % b)
	}
}

func main() {
	if len(os.Args) != 4 {
		return
	}
	a, okA := parseInt(os.Args[1])
	b, okB := parseInt(os.Args[3])
	if !okA || !okB {
		return
	}
	doop(a, os.Args[2], b)
}
