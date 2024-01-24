package piscine

type food struct {
	burger  int
	chips   int
	nuggets int
}

func FoodDeliveryTime(order string) int {
	cooktime := food{burger: 15, chips: 10, nuggets: 12}
	if order == "burger" {
		return cooktime.burger
	} else if order == "chips" {
		return cooktime.chips
	} else if order == "nuggets" {
		return cooktime.nuggets
	}
	return 404
}
