package piscine

var (
	emptyslice []int
	result     []int
)

func DescendAppendRange(max, min int) []int {
	if max <= min {
		return emptyslice
	} else {
		for i := max; i > min; i-- {
			result = append(result, i)
		}
	}
	return result
}
