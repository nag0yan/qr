package gf

import "fmt"

// Mul multiplies two elements in GF(256) using the properties of logarithms
func Mul(a, b int) int {
	if a == 0 || b == 0 {
		return 0
	}
	logA, err := Log(a)
	if err != nil {
		return 0
	}
	logB, err := Log(b)
	if err != nil {
		return 0
	}
	return Exp(logA + logB)
}

// Div divides two elements in GF(256) using the properties of logarithms
func Div(a, b int) (int, error) {
	if b == 0 {
		return 0, fmt.Errorf("division by zero")
	}
	if a == 0 {
		return 0, nil
	}
	logA, err := Log(a)
	if err != nil {
		return 0, err
	}
	logB, err := Log(b)
	if err != nil {
		return 0, err
	}
	return Exp(logA - logB + N), nil
}
