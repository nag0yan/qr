package qr_test

import (
	"bytes"
	"testing"

	"github.com/nag0yan/qr"
)

func TestBitBuffer_WriteBits(t *testing.T) {
	tests := []struct {
		value int
		n     int
		want  []byte
	}{
		{value: 0b101, n: 3, want: []byte{0b10100000}},
		{value: 0b1101, n: 4, want: []byte{0b11010000}},
		{value: 0b11111111, n: 8, want: []byte{0b11111111}},
		{value: 0b10101010, n: 8, want: []byte{0b10101010}},
		{value: 0b1111101001, n: 10, want: []byte{0b11111010, 0b01000000}},
		{value: 0, n: 0, want: []byte{}},
		{value: 0b1, n: 10, want: []byte{0b00000000, 0b01000000}},
		{value: -1, n: 8, want: []byte{0b11111111}},
		{value: 0b1111101001, n: 2, want: []byte{0b01000000}},
	}

	for _, tt := range tests {
		bb := &qr.BitBuffer{}
		bb.WriteBits(tt.value, tt.n)
		if !bytes.Equal(bb.Bytes(), tt.want) {
			t.Errorf("WriteBits(%d, %d) = %08b; want %08b", tt.value, tt.n, bb.Bytes(), tt.want)
		}
	}
}
