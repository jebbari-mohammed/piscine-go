package piscine

func CountIf(f func(string) bool, tab []string) int {
	count := 0
	for i := 0; i <= len(tab)-1; i++ {
		if f(tab[i]) == true {
			count++
		}
	}
	return count
}
