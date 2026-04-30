package gf

import "fmt"

const n = 255            // n is the number of non-zero elements in GF(256)
const poly = 0x11d       // 0x11d is the irreducible polynomial used for GF(256), which is x^8 + x^4 + x^3 + x^2 + 1
var exp_table [n]int     // exp_table[i] = 2^i in GF(256)
var log_table [n + 1]int // log_table[x] = i such that exp_table[i] = x

// init initializes the exp_table and log_table for GF(256)
func init() {
	x := 1
	for i := 0; i < n; i++ {
		exp_table[i] = x
		log_table[x] = i

		x <<= 1
		if x >= 256 {
			x = Add(x, poly)
		}
	}
}

// Exp returns the value of 2^i in GF(256)
func Exp(i int) int {
	return exp_table[i%n]
}

// Log returns the discrete logarithm of x to the base 2 in GF(256)
func Log(x int) (int, error) {
	if x == 0 {
		return 0, fmt.Errorf("log(0) is undefined")
	}
	x %= (n + 1)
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
	return Exp(logA - logB + n), nil
}
