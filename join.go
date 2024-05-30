package piscine

func Join(strs []string, sep string) string {
	var res string

	if len(strs) == 0 {
		return ""
	}
	for i := 0; i < len(strs); i++ {
		res = res + strs[i] + ":"
	}
	return res
}
