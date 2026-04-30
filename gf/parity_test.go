package gf_test

import (
	"math/rand"
	"testing"

	"github.com/nag0yan/qr/gf"
)

func TestCalcParity(t *testing.T) {
	tests := []struct {
		data []int
		k    int
	}{
		{[]int{1, 2, 3}, 2},
		{[]int{10, 20, 30}, 3},
		{[]int{255, 255, 255}, 4},
		{[]int{64, 196, 137, 241, 101, 198, 230, 230, 154, 39, 137, 137, 137, 137, 137, 137}, 10},
	}
	for _, tt := range tests {
		got, err := gf.CalcParity(tt.data, tt.k)
		if err != nil {
			t.Errorf("CalcParity(%v, %d) returned error: %v", tt.data, tt.k, err)
		}
		combined := append(tt.data, got...)
		r, err := gf.PolyDiv(combined, gf.GenPoly(tt.k))
		if err != nil {
			t.Errorf("Error dividing combined data and parity by generator polynomial: %v", err)
		}

		if !gf.PolyEqual(r, make([]int, tt.k)) {
			t.Errorf("CalcParity(%v, %d) = %v; combined with data gives non-zero remainder: %v", tt.data, tt.k, got, r)
		}
	}
}

func TestCalcParityInvalidK(t *testing.T) {
	_, err := gf.CalcParity([]int{1, 2, 3}, 0)
	if err == nil {
		t.Error("CalcParity with k=0 should return an error, but got nil")
	}
	_, err = gf.CalcParity([]int{1, 2, 3}, -1)
	if err == nil {
		t.Error("CalcParity with negative k should return an error, but got nil")
	}
}

func TestCalcParityRandom(t *testing.T) {
	dataLen := rand.Intn(100) + 1 // Random data length between 1 and 100
	data := make([]int, dataLen)
	for i := range data {
		data[i] = rand.Intn(256) // Random byte value between 0 and 255
	}
	k := rand.Intn(30) + 1
	parity, err := gf.CalcParity(data, k)
	if err != nil {
		t.Fatalf("CalcParity returned error: %v", err)
	}

	combined := append(data, parity...)
	r, err := gf.PolyDiv(combined, gf.GenPoly(k))
	if err != nil {
		t.Fatalf("Error dividing combined data and parity by generator polynomial: %v", err)
	}

	if !gf.PolyEqual(r, make([]int, k)) {
		t.Errorf("CalcParity with random data and k=%d produced parity that does not yield zero remainder: %v", k, r)
	}
}
