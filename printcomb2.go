package piscine

import "github.com/01-edu/z01"

func PrintComb2() {
	for i := 0; i < 100; i++ {
		for j := i + 1; j < 100; j++ {
			z01.PrintRune("%02d %02d", i, j)
			if i != 98 || j != 99 {
				z01.PrintRune(", ")
			}
		}
	}
	z01.PrintRune()
}
