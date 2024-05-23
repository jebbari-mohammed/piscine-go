package main

import (
	"fmt"
)

func Index(s string, toFind string) int {
	n := 0
	x := 0
	y := len(toFind)
	for range s {
		if []rune(toFind)[n] == []rune(s)[x] {
			if y == 1 {
				return n
			}
			if y > 1 {
				for range toFind {
					n++
					if []rune(toFind)[n] == []rune(s)[x+n] {
						return x
					} else {
						n--
					}
				}
			}
		}
		x++
	}
	if n == 0 {
		return -1
	}
	return n
}

func main() {
	fmt.Println(Index("=6At}?A;oh8`z", "A;o"))
	fmt.Println(Index("Salut!", "alu"))
	fmt.Println(Index("Ola!", "hOl"))
}
