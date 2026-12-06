package shipping

import "errors"

func Shipping(weight int, express bool, member bool) (int, error) {
	if weight <= 0 {
		return 0, errors.New("weight must be positive")
	}
	if weight >= 50 {
		return 40, nil
	}
	cost := 5 + weight*2
	if express {
		cost *= 2
	}
	if member && express {
		cost -= 3
	}
	return cost, nil
}
