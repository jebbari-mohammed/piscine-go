package piscine

func ToLower(s string) string {
	y := []rune(s)
	for i, x := range y {
		if x >= 'a' || x <= 'z' {
			y[i] = x + ('a' - 'A')
		}
	}
	return string(y)
}
