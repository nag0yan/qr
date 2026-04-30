package gf

import "fmt"

func PolyEqual(f, g []int) bool {
	if len(f) != len(g) {
		return false
	}
	for i := range f {
		if f[i] != g[i] {
			return false
		}
	}
	return true
}

func PolyMul(f, g []int) []int {
	r := make([]int, len(f)+len(g)-1)
	for i, a := range f {
		for j, b := range g {
			r[i+j] ^= Mul(a, b)
		}
	}
	return r
}

// PolyDiv return the remainder of f divided by g. If g is the zero polynomial, it returns an error.
func PolyDiv(f, g []int) (r []int, err error) {
	if len(g) == 0 {
		return nil, fmt.Errorf("division by zero polynomial")
	}
	r = make([]int, len(f))
	copy(r, f)
	for len(r) >= len(g) {
		coef := r[0]
		if coef != 0 {
			for i := range g {
				r[i] ^= Mul(coef, g[i])
			}
		}
		r = r[1:]
	}
	return r, nil
}
