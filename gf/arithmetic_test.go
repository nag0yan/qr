package gf_test

import (
	"testing"

	"github.com/nag0yan/qr/gf"
)

func TestMul(t *testing.T) {
	tests := []struct {
		a, b int
		want int
	}{
		{a: 0, b: 0, want: 0},
		{a: 0, b: 1, want: 0},
		{a: 1, b: 0, want: 0},
		{a: 1, b: 1, want: 1},
		{a: 2, b: 3, want: 6},
		{a: 5, b: 10, want: 34},
		{a: 255, b: 255, want: 226},
	}

	for _, tt := range tests {
		if got := gf.Mul(tt.a, tt.b); got != tt.want {
			t.Errorf("Mul(%d, %d) = %d; want %d", tt.a, tt.b, got, tt.want)
		}
	}
}

func TestDiv(t *testing.T) {
	tests := []struct {
		a, b int
		want int
	}{
		{a: 0, b: 1, want: 0},
		{a: 1, b: 1, want: 1},
		{a: 2, b: 2, want: 1},
		{a: 6, b: 3, want: 2},
		{a: 34, b: 10, want: 5},
		{a: 226, b: 255, want: 255},
	}

	for _, tt := range tests {
		got, err := gf.Div(tt.a, tt.b)
		if err != nil {
			t.Errorf("Div(%d, %d) returned error: %v", tt.a, tt.b, err)
			continue
		}
		if got != tt.want {
			t.Errorf("Div(%d, %d) = %d; want %d", tt.a, tt.b, got, tt.want)
		}
	}
}

func TestDivByZero(t *testing.T) {
	_, err := gf.Div(1, 0)
	if err == nil {
		t.Error("Div(1, 0) should return an error, but got nil")
	}
}
