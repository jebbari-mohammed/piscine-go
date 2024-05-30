package piscine

func ShoppingSummaryCounter(str string) map[string]int {
	k := 0
	for a, i := range str {
		for b, j := range str {
			if i == j && a != b {
				k++
			}
		}
	}
	mymap := map[string]int{
		"Burger": k,
		"Water":  k,
		"Carrot": k,
		"Coffe":  k,
		"Chips":  k,
	}

	return mymap
}
