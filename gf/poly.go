package gf

func PolyMul(p, q []int) []int {
	r := make([]int, len(p)+len(q)-1)
	for i, a := range p {
		for j, b := range q {
			r[i+j] ^= Mul(a, b)
		}
	}
	return r
}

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
