package piscine

func IterativeFactorial(nb int) int {
	if nb == 0 {
		return (1)
	}

	if nb > 0 && nb <= 200 {
		for i := nb - 1; i > 0; i-- {
			nb = nb * i
		}
		return (nb)
	}
	return 0
}
