package piscine

func Index(s string, toFind string) int {
	n := 0
	x := 0
	for range s {
		if []rune(toFind)[0] == []rune(s)[x] {
			n++
			return x
		}
		x++
	}
	if n == 0 {
		return -1
	}
	return n
}
