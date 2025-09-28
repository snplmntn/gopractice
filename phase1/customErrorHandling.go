package phase1

import "errors"

func Divide(a, b int) (int, error) {
	var err error
	if b == 0 {
		err = errors.New("divisor cannot be 0")
		return 0, err
	}

	return a / b, err
}