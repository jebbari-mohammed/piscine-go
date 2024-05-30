package piscine

import (
	"strings"
)

func StringToIntSlice(str string) []int {
	words := strings.Fields(str)
	var result []int

	for _, word := range words {
		if len(word) > 0 {
			result = append(result, int(word[0]))
		}
	}
	return result
}
