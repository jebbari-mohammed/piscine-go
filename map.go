package piscine

func Map(f func(int) bool, a []int) []bool {
	var result []bool
	for _, x := range a {
		result = append(result, f(x))
	}
	return result
}
