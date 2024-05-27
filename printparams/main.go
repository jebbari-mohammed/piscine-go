package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	if len(os.Args) > 0 {

		// programName = programName[2:]
		for i := 1; i < len(os.Args); i++ {
			programName := os.Args[i]
			for _, char := range programName {
				z01.PrintRune(char)
			}
		}
		z01.PrintRune('\n')
	}
}
