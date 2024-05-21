package piscine

var k string

func FishAndChips(n int) string {
	if n%2 == 0 && n%3 == 0 && n > 0 {
		k = "fish and chips"
	} else if n%2 == 0 && n > 0 {
		k = "fish"
	} else if n%3 == 0 && n > 0 {
		k = "ships"
	} else if n < 0 {
		k = "error : number is negative"
	} else if n%2 != 0 && n%3 != 0 && n > 0 {
		k = "error : non divirsible"
	}
	return (k)
}
