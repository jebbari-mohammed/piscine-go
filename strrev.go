package piscine

func StrRev(s string) string {
	y := []rune(s)
	count := len(y)
	reversed := ""
	for i := count - 1; i >= 0; i-- {
		reversed = reversed + string(y[i])
	}
	return reversed
}
