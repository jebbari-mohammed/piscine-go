package piscine

func ReverseMenuIndex(menu []string) []string {
	str := make([]string, len(menu))
	j := 0
	for i := len(menu) - 1; i >= 0; i-- {
		str[j] = menu[i]
		j++
	}
	return str
}
