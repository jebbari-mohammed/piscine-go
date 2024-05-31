package piscine

func ActiveBits(n int) int {
	count := 0
	for n != 0 {
		count = count + (n % 2)
		n /= 2
	}
	return count
}
