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

	for i := 0; i < len(f)-len(g)+1; i++ {
		coef := r[i]
		if coef != 0 {
			pivot, err := Div(coef, g[0])
			if err != nil {
				return nil, fmt.Errorf("division error: %v", err)
			}
			for j := 0; j < len(g); j++ {
				r[i+j] ^= Mul(pivot, g[j])
			}
		}
	}
	l := len(r) - (len(g) - 1)
	return r[l:], nil
}

func GenPoly(k int) []int {
	g := []int{1}

	for i := 0; i < k; i++ {
		g = PolyMul(g, []int{1, Exp(i)})
	}
	return g
}
