package piscine

type food struct {
	burger   int
	chips    int
	nuggets  int
	preptime int
}

func FoodDeliveryTime(order string) int {
	price := food{burger: 15, chips: 10, nuggets: 12}
	switch order {
	case "burger":
		return price.burger
	case "chips":
		return price.chips
	case "nuggets":
		return price.nuggets
	default:
		// Return 0 for unknown orders
		return 404
	}
}
