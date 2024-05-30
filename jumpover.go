package piscine

func JumpOver(str string) string {
	if str == "" {
		return "\n"
	}
	var res string
	for i, c := range str {
		if (i+1)%3 == 0 {
			res = res + string(c)
		}
	}
	return res + "\n"
}
