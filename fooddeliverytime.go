package piscine

type food struct {
	burger   int
	chips    int
	nuggets  int
	preptime int
}

func FoodDeliveryTime(order string) int {
	price := food{burger: 15, chips: 10, nuggets: 12}
	if order == "burger" {
		return price.burger
	}
	if order == "chips" {
		return price.chips
	}
	if order == "nuggets" {
		return price.nuggets
	}
	return 404
}
