package piscine

func isit(s string) bool {
	for _, x := range s {
		if x == '-' {
			return true
			break
		}
		if x >= '0' && x <= '9' {
			return false
			break
		}
	}
	return false
}

func TrimAtoi(s string) int {
	y := []rune(s)
	result := 0
	t := 1
	for i := 0; i <= len(y)-1; i++ {
		if isit(s) == true {
			t = -1
		}
		if y[i] >= '0' && y[i] <= '9' {
			result = result*10 + int(y[i]-'0')
		}
	}
	return result * t
}
