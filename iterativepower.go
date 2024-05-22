package piscine

func IterativePower(nb int, power int) int {
	res := 1
	if nb > 0 && power > 0 {
		for i := 1; i <= power; i++ {
			res = res * nb
		}
		return res
	}
	return 0
}
