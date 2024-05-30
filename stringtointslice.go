package piscine

func StringToIntSlice(str string) []int {
	var hu []int

	for _, char := range str {
		ki := int(char)
		hu = append(hu, ki)
	}
	return hu
}
