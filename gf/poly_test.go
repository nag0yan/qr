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

func TestPolyDiv(t *testing.T) {
	tests := []struct {
		name    string
		f, g    []int
		wantR   []int
		wantErr bool
	}{
		{
			name:    "division by same poly",
			f:       []int{1, 2, 3},
			g:       []int{1, 2, 3},
			wantR:   []int{0, 0},
			wantErr: false,
		},
		{
			name:    "division by higher degree poly",
			f:       []int{1, 2},
			g:       []int{1, 2, 3},
			wantR:   []int{1, 2},
			wantErr: false,
		},
		{
			name:    "division by one",
			f:       []int{1, 2, 3},
			g:       []int{1},
			wantR:   []int{},
			wantErr: false,
		},
		{
			name:    "GF256 specific",
			f:       []int{2, 3},
			g:       []int{1, 1},
			wantR:   []int{1},
			wantErr: false,
		},
		{
			name:    "division by zero poly",
			f:       []int{1, 2, 3},
			g:       []int{},
			wantR:   nil,
			wantErr: true,
		},
	}
	for _, tt := range tests {
		gotR, err := gf.PolyDiv(tt.f, tt.g)
		if (err != nil) != tt.wantErr {
			t.Errorf("PolyDiv(%v, %v) error = %v; wantErr %v", tt.f, tt.g, err, tt.wantErr)
			continue
		}
		if !tt.wantErr {
			if !gf.PolyEqual(gotR, tt.wantR) {
				t.Errorf("PolyDiv(%v, %v) gotR = %v; wantR %v", tt.f, tt.g, gotR, tt.wantR)
			}
		}
	}
}

func TestGenPoly(t *testing.T) {
	tests := []struct {
		k    int
		want []int
	}{
		{0, []int{1}},
		{1, []int{1, 1}},
		{2, []int{1, 3, 2}},
		{3, []int{1, 7, 14, 8}},
		{7, []int{1, 127, 122, 154, 164, 11, 68, 117}},
		{10, []int{1, 216, 194, 159, 111, 199, 94, 95, 113, 157, 193}},
	}

	for _, tt := range tests {
		if got := gf.GenPoly(tt.k); !gf.PolyEqual(got, tt.want) {
			t.Errorf("GenPoly(%v) = %v; want %v", tt.k, got, tt.want)
		}
	}
}
