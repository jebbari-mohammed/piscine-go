package piscine

func Index(s string, toFind string) int {
	n := 0
	x := 0
	y := len(toFind)
	for range s {
		if []rune(toFind)[n] == []rune(s)[x] {
			if y >= 1 {
				n++
				if []rune(toFind)[n] == []rune(s)[x+1] {
					return x
				} else {
					n--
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
