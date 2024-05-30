package piscine

// emptyslice []int
var result []int

func DescendAppendRange(max, min int) []int {
	if max <= min {
		return []int{}
	} else {
		for i := max; i > min; i-- {
			result = append(result, i)
		}
	}
	return result
}
