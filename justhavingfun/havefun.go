package main

import (
	"github.com/01-edu/z01"
)

func QuadA(x, y int) {
	if x <= 0 || y <= 0 {
		print()
		//	return
	} else {
		for i := 0; i <= y-1; i++ {
			for j := 0; j <= x-1; j++ {
				if j == 0 || j == x-1 {
					if i == 0 || i == y-1 {
						z01.PrintRune('o')
					} else {
						z01.PrintRune('|')
					}
				} else {
					if i == 0 || i == y-1 {
						z01.PrintRune('-')
					} else {
						z01.PrintRune(' ')
					}
				}
			}
			z01.PrintRune('\n')
		}
	}
}

func main() {
	QuadA(7, 5)
}
