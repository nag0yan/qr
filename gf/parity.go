package gf

import "fmt"

// CalcParity calculates the parity bytes for the given data using Reed-Solomon error correction. It takes the data as a slice of integers and the number of parity bytes k, and returns the parity bytes as a slice of integers. If k is non-positive, it returns an error.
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
