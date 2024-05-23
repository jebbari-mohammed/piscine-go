package piscine

func FindNextPrime(nb int) int {
	if nb > 1 {
		for i := nb; i < 9223372036854775807; i++ {
			if IsPrime(i) {
				return i
			}
		}
	}
	return 2
}
