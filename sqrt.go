package piscine

func Sqrt(nb int) int {
	if nb > 1 {
		for n := 1; n < nb; n++ {
			if nb == n*n {
				return n
			}
		}
	}
	return 0
}
