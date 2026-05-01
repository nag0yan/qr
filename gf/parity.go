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

func CalcParityBytes(data []byte, k int) ([]byte, error) {
	intData := make([]int, len(data))
	for i, b := range data {
		intData[i] = int(b)
	}
	parityInts, err := CalcParity(intData, k)
	if err != nil {
		return nil, err
	}
	parityBytes := make([]byte, len(parityInts))
	for i, v := range parityInts {
		parityBytes[i] = byte(v)
	}
	return parityBytes, nil
}
