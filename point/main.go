package main

import "github.com/01-edu/z01"

type point struct {
	x int
	y int
}

func setPoint(ptr *point) {
	ptr.x = 42
	ptr.y = 21
}

func main() {
	points := &point{}
	setPoint(points)
	msg := []rune{'x', ' ', '=', ' ', '4', '2', ',', ' ', 'y', ' ', '=', ' ', '2', '1', '\n'}
	for _, r := range msg {
		z01.PrintRune(r)
	}
}
