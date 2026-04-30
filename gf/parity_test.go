package gf_test

import (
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
