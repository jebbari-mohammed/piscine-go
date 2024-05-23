package piscine

func NRune(s string, n int) rune {
	i := 1
	for range s {
		i = i + 1
	}
	if n >= i || n <= 0 {
		return 0
	}
	return []rune(s)[n-1]
}
