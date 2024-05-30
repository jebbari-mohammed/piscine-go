package piscine

func Abort(a, b, c, d, e int) int {
	y := []int{a, b, c, d, e}
	for i := 0; i < 5; i++ {
		for j := i + 1; j < 4; j++ {
			if y[j] > y[j+1] {
				y[j], y[j+1] = y[j+1], y[j]
			}
		}
	}
	return y[2]
}
