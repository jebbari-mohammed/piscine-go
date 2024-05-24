package piscine

func IsPrintable(s string) bool {
	for _, x := range s {
		if (x < 'A' || x > 'Z') || (x < 'a' || x > 'z') || (x < '!' || x > '/') || (x < ':' || x > '@') || (x < '0' || x > '9') || (x < '[' || x > '`') || (x < '{' || x > '~') {
			return false
		}
	}
	return true
}
