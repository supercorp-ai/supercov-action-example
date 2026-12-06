package shipping

import "errors"

func Shipping(weight int, express bool) (int, error) {
	if weight <= 0 {
		return 0, errors.New("weight must be positive")
	}
	cost := 5 + weight*2
	if express {
		cost *= 2
	}
	return cost, nil
}
