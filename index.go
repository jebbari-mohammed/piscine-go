package main

import (
	"fmt"
)

func Index(s string, toFind string) int {
	n := 0
	x := 0
	for range s {
		if []rune(toFind)[0] == []rune(s)[x] {
			return x
		}
		x++
	}
	if n == 0 {
		return -1
	}
	return n
}

func main() {
	fmt.Println(Index("l%F8eVjz_KarO", "jz_Kar"))
	fmt.Println(Index("Salut!", "alu"))
	fmt.Println(Index("Ola!", "hOl"))
}
