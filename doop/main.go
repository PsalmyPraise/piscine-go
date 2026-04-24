package main

import (
	"fmt"
	"math"
	"os"
	"strconv"
)

func main() {
	if len(os.Args) != 4 {
		return
	}

	a, errA := strconv.ParseInt(os.Args[1], 10, 64)
	op := os.Args[2]
	b, errB := strconv.ParseInt(os.Args[3], 10, 64)

	if errA != nil || errB != nil {
		return
	}

	switch op {
	case "+":
		if (b > 0 && a > math.MaxInt64-b) || (b < 0 && a < math.MinInt64-b) {
			return
		}
		fmt.Println(a + b)
	case "-":
		if (b < 0 && a > math.MaxInt64+b) || (b > 0 && a < math.MinInt64+b) {
			return
		}
		fmt.Println(a - b)
	case "*":
		if a != 0 && b != 0 {
			if (a > 0 && b > 0 && a > math.MaxInt64/b) ||
				(a < 0 && b < 0 && a < math.MaxInt64/b) ||
				(a > 0 && b < 0 && b < math.MinInt64/a) ||
				(a < 0 && b > 0 && a < math.MinInt64/b) {
				return
			}
		}
		fmt.Println(a * b)
	case "/":
		if b == 0 {
			fmt.Println("No division by 0")
			return
		}
		fmt.Println(a / b)
	case "%":
		if b == 0 {
			fmt.Println("No modulo by 0")
			return
		}
		fmt.Println(a % b)
	default:
		return
	}
}
