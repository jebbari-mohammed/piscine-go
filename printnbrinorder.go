package piscine

import "github.com/01-edu/z01"

func PrintNbrInOrder(n int) {
	var slr []rune
	var m int
	if n >= 0 {
		if n == 0 {
			z01.PrintRune('0')
		}
		for i := 0; i <= 19; i++ {
			if n == 0 {
				break
			}
			m = n % 10
			n = n / 10
			slr = append(slr, rune(m+'0'))
		}

		for j := 0; j < len(slr)-1; j++ {
			for k := 0; k < len(slr)-j-1; k++ {
				if slr[k] > slr[k+1] {
					slr[k], slr[k+1] = slr[k+1], slr[k]
				}
			}
		}
	}
	for _, v := range slr {
		z01.PrintRune(v)
	}
}
