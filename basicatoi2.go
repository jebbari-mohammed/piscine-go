package piscine

func BasicAtoi2(s string) int {
	y := []rune(s)
	result := 0
	for _, char := range y {
		if char >= '0' && char <= '9' {
			result = result*10 + int(char-'0')
		} else {
			return 0
		}
	}
	return result
}
