package piscine

func Compact(ptr *[]string) int {
	Slice := []string{}
	for _, value := range *ptr {
		if value != "" {
			Slice = append(Slice, value)
		}
	}
	*ptr = Slice
	return len(Slice)
}
