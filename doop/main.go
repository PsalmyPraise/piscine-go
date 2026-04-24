package main

import (
	"os"
)

const (
	maxInt64 = int64(^uint64(0) >> 1)
	minInt64 = -maxInt64 - 1
)

func atoi(s string) (int64, bool) {
	if len(s) == 0 {
		return 0, false
	}

	negative := false
	i := 0

	if s[0] == '-' {
		negative = true
		i++
	} else if s[0] == '+' {
		i++
	}

	if i == len(s) {
		return 0, false
	}

	var result int64
	for ; i < len(s); i++ {
		ch := s[i]
		if ch < '0' || ch > '9' {
			return 0, false
		}
		digit := int64(ch - '0')
		// check overflow before multiplying
		if result > (maxInt64-digit)/10 {
			return 0, false
		}
		result = result*10 + digit
	}

	if negative {
		return -result, true
	}
	return result, true
}

func printInt(n int64) {
	if n == 0 {
		os.Stdout.WriteString("0\n")
		return
	}

	if n < 0 {
		os.Stdout.WriteString("-")
		n = -n
	}

	buf := [20]byte{}
	i := 20
	for n > 0 {
		i--
		buf[i] = byte(n%10) + '0'
		n /= 10
	}
	os.Stdout.Write(buf[i:])
	os.Stdout.WriteString("\n")
}

func main() {
	if len(os.Args) != 4 {
		return
	}

	a, okA := atoi(os.Args[1])
	op := os.Args[2]
	b, okB := atoi(os.Args[3])

	if !okA || !okB {
		return
	}

	switch op {
	case "+":
		if (b > 0 && a > maxInt64-b) || (b < 0 && a < minInt64-b) {
			return
		}
		printInt(a + b)
	case "-":
		if (b < 0 && a > maxInt64+b) || (b > 0 && a < minInt64+b) {
			return
		}
		printInt(a - b)
	case "*":
		if a != 0 && b != 0 {
			if (a > 0 && b > 0 && a > maxInt64/b) ||
				(a < 0 && b < 0 && a < maxInt64/b) ||
				(a > 0 && b < 0 && b < minInt64/a) ||
				(a < 0 && b > 0 && a < minInt64/b) {
				return
			}
		}
		printInt(a * b)
	case "/":
		if b == 0 {
			os.Stdout.WriteString("No division by 0\n")
			return
		}
		printInt(a / b)
	case "%":
		if b == 0 {
			os.Stdout.WriteString("No modulo by 0\n")
			return
		}
		printInt(a % b)
	default:
		return
	}
}
