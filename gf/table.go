package gf

import "fmt"

const N = 255            // n is the number of non-zero elements in GF(256)
const P = 0x11d          // 0x11d is the irreducible polynomial used for GF(256), which is x^8 + x^4 + x^3 + x^2 + 1
var exp_table [N]int     // exp_table[i] = 2^i in GF(256)
var log_table [N + 1]int // log_table[x] = i such that exp_table[i] = x

// init initializes the exp_table and log_table for GF(256)
func init() {
	x := 1
	for i := 0; i < N; i++ {
		exp_table[i] = x
		log_table[x] = i

		x <<= 1
		if x >= 256 {
			x ^= P
		}
	}
}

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
