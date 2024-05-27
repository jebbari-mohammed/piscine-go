package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	// Checking if there are arguments provided
	if len(os.Args) > 0 {
		programName := os.Args[0]
		programName = programName[2:]
		for _, char := range programName {
			z01.PrintRune(char)
		}
		z01.PrintRune('\n')
	}
}
