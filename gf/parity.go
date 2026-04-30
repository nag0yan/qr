package gf

import "fmt"

func CalcParity(data []int, k int) ([]int, error) {
	if k <= 0 {
		return nil, fmt.Errorf("invalid value for k: %d", k)
	}
	g := GenPoly(k)

	msg := make([]int, len(data)+k)
	copy(msg, data)

	r, err := PolyDiv(msg, g)
	if err != nil {
		return nil, fmt.Errorf("error calculating parity: %v", err)
	}
	return r, nil
}
