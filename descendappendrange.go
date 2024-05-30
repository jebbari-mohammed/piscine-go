package piscine

// emptyslice []int

func DescendAppendRange(max, min int) []int {
	result := []int{}

	if max >= min {
		for i := max; i > min; i-- {
			result = append(result, i)
		}
	}
	return result
}
