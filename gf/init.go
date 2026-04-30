package gf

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
			x = Add(x, P)
		}
	}
}
