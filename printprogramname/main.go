package main

import (
	"os"
	"path/filepath"

	"github.com/01-edu/z01"
)

func main() {
	// Checking if there are arguments provided
	if len(os.Args) > 0 {
		programName := filepath.Base(os.Args[0])
		for _, char := range programName {
			z01.PrintRune(char)
		}
		z01.PrintRune('\n')
	}
}
