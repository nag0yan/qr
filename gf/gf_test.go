package gf_test

import (
	"testing"

	"github.com/nag0yan/qr/gf"
)

func TestExp(t *testing.T) {
	tests := []struct {
		i    int
		want int
	}{
		{i: 0, want: 1},
		{i: 1, want: 2},
		{i: 2, want: 4},
		{i: 3, want: 8},
		{i: 4, want: 16},
		{i: 5, want: 32},
		{i: 6, want: 64},
		{i: 7, want: 128},
		{i: 8, want: 29},
		{i: 255, want: 1},
	}

	for _, tt := range tests {
		if got := gf.Exp(tt.i); got != tt.want {
			t.Errorf("Exp(%d) = %d; want %d", tt.i, got, tt.want)
		}
	}
}

func TestLog(t *testing.T) {
	tests := []struct {
		x    int
		want int
	}{
		{x: 1, want: 0},
		{x: 2, want: 1},
		{x: 4, want: 2},
		{x: 8, want: 3},
		{x: 16, want: 4},
		{x: 32, want: 5},
		{x: 64, want: 6},
		{x: 128, want: 7},
		{x: 29, want: 8},
		{x: 255, want: 175},
	}

	for _, tt := range tests {
		got, err := gf.Log(tt.x)
		if err != nil {
			t.Errorf("Log(%d) returned error: %v", tt.x, err)
		}
		if got != tt.want {
			t.Errorf("Log(%d) = %d; want %d", tt.x, got, tt.want)
		}
	}
}

func TestLogZero(t *testing.T) {
	_, err := gf.Log(0)
	if err == nil {
		t.Error("Log(0) should return an error, but got nil")
	}
}

func TestAdd(t *testing.T) {
	tests := []struct {
		a, b int
		want int
	}{
		{a: 0, b: 0, want: 0},
		{a: 0, b: 1, want: 1},
		{a: 1, b: 0, want: 1},
		{a: 1, b: 1, want: 0},
		{a: 2, b: 3, want: 1},
		{a: 5, b: 10, want: 15},
		{a: 255, b: 255, want: 0},
	}

	for _, tt := range tests {
		if got := gf.Add(tt.a, tt.b); got != tt.want {
			t.Errorf("Add(%d, %d) = %d; want %d", tt.a, tt.b, got, tt.want)
		}
	}
}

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
