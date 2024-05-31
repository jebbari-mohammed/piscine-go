package piscine

func StringToIntSlice(str string) []int {
	var y []int

	for _, char := range str {
		x := int(char)
		y = append(y, x)
	}
	return y
}
