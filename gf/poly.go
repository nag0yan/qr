package gf

import "fmt"

func PolyEqual(p, q []int) bool {
	if len(p) != len(q) {
		return false
	}
	for i := range p {
		if p[i] != q[i] {
			return false
		}
	}
	return true
}

func PolyMul(p, q []int) []int {
	r := make([]int, len(p)+len(q)-1)
	for i, a := range p {
		for j, b := range q {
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
