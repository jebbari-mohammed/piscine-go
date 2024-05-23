package piscine

func Index(s string, toFind string) int {
	n := 0
	x := 0
	y := len(toFind)
	for range s {
		if []rune(toFind)[n] == []rune(s)[x] {
			n++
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
						return -1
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
