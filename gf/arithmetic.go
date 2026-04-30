package gf

import "fmt"

// Exp returns the value of 2^i in GF(256)
func Exp(i int) int {
	return exp_table[i%N]
}

// Log returns the discrete logarithm of x to the base 2 in GF(256)
func Log(x int) (int, error) {
	if x == 0 {
		return 0, fmt.Errorf("log(0) is undefined")
	}
	x %= (N + 1)
	return log_table[x], nil
}

// Add performs addition in GF(256) using bitwise XOR
func Add(a, b int) int {
	return a ^ b
}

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
