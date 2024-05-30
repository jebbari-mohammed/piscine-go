package piscine

func Abort(a, b, c, d, e int) int {
	y := []int{a, b, c, d, e}
	for i := 0; i < len(y)-1; i++ {
		for j := i + 1; j < len(y)-1; j++ {
			if y[i] < y[j] {
				y[i], y[j] = y[j], y[i]
			}
		}
	}
	return y[2]
}
