package piscine

func AlphaCount(s string) int {
	n := 0
	x := 0
	for range s {
		if ([]rune(s)[x] >= 'a' && []rune(s)[x] <= 'z') || ([]rune(s)[x] >= 'A' && []rune(s)[x] <= 'Z') {
			n++
		}
		x++
	}
	return n
}
