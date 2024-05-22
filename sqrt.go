package piscine

func Sqrt(nb int) int {
	for n := 1; n <= nb; n++ {
		if nb == n*n {
			return n
		}
	}
	return 0
}
