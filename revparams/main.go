package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	for i := len(os.Args) - 1; i > 0; i-- {
		prog := os.Args[i]
		for _, x := range prog {
			z01.PrintRune(x)
		}
		z01.PrintRune('\n')
	}
}
