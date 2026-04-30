package gf_test

import (
	"testing"

	"github.com/nag0yan/qr/gf"
)

func TestPolyMul(t *testing.T) {
	tests := []struct {
		p, q []int
		want []int
	}{
		{[]int{1}, []int{1}, []int{1}},
		{[]int{1, 0}, []int{1, 0}, []int{1, 0, 0}},
		{[]int{1, 1}, []int{1, 1}, []int{1, 0, 1}},
		{[]int{2, 3}, []int{4, 5}, []int{8, 6, 15}},
	}
	for _, tt := range tests {
		if got := gf.PolyMul(tt.p, tt.q); !gf.PolyEqual(got, tt.want) {
			t.Errorf("PolyMul(%v, %v) = %v; want %v", tt.p, tt.q, got, tt.want)
		}
	}
}

func TestPolyEqual(t *testing.T) {
	tests := []struct {
		p, q []int
		want bool
	}{
		{[]int{1}, []int{1}, true},
		{[]int{1, 0}, []int{1, 0}, true},
		{[]int{1, 1}, []int{1, 1}, true},
		{[]int{2, 3}, []int{2, 3}, true},
		{[]int{1}, []int{0}, false},
		{[]int{1, 0}, []int{0, 1}, false},
	}
	for _, tt := range tests {
		if got := gf.PolyEqual(tt.p, tt.q); got != tt.want {
			t.Errorf("PolyEqual(%v, %v) = %v; want %v", tt.p, tt.q, got, tt.want)
		}
	}
}
