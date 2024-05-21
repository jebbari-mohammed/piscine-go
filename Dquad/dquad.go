package main

import (
	"github.com/01-edu/z01"
)

func QuadA(x, y int) {
	for i := 0; i <= y-1; i++ {
		for j := 0; j <= x-1; j++ {
			if i == 0 || i == y-1 {
				if j == 0 {
					z01.PrintRune('A')
				}
				if j == x-1 && j != 0 {
					z01.PrintRune('C')
				}

				if j > 0 && j < x-1 {
					z01.PrintRune('B')
				}
			} else if j > 0 && j < x-1 {
				z01.PrintRune(' ')
			}
			if j == 0 || j == x-1 {
				if i > 0 && i < y-1 {
					z01.PrintRune('B')
				}
			}
		}
		z01.PrintRune('\n')
	}
}

func main() {
	QuadA(1, 1)
}
