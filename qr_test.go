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

func sum(a []int) int {
	s := 0
	for _, v := range a {
		s += v
	}
	return s
}

func TestNewErrorCorrectionLevel(t *testing.T) {
	tests := []struct {
		level int
	}{
		{level: qr.Low},
		{level: qr.Medium},
		{level: qr.Quartile},
		{level: qr.High},
	}
	for _, tt := range tests {
		ecl := qr.NewErrorCorrectionLevel(tt.level)
		msgLen := ecl.MsgLen()
		dataBlockLens := ecl.DataBlockLens()
		wantMsgLen := sum(dataBlockLens)
		if msgLen != wantMsgLen {
			t.Errorf("NewErrorCorrectionLevel(%d) = msgLen = %d; want %d", tt.level, msgLen, wantMsgLen)
		}
	}
}

func TestGenMsg(t *testing.T) {
	data := "123, Hello!"
	ecLevel := qr.NewErrorCorrectionLevel(qr.Medium)
	msg := qr.GenMsg(data, ecLevel)
	if len(msg) != ecLevel.MsgLen() {
		t.Errorf("GenMsg(%q, %v) = len(msg) = %d; want %d", data, ecLevel, len(msg), ecLevel.MsgLen())
	}
	if msg[0] != 0x40 {
		t.Errorf("GenMsg(%q, %v) = msg[0] = 0x%02x; want 0x40", data, ecLevel, msg[0])
	}
	if msg[1] != 0x00 {
		t.Errorf("GenMsg(%q, %v) = msg[1] = 0x%02x; want 0x0b", data, ecLevel, msg[1])
	}
	if msg[2] != 0xb3 {
		t.Errorf("GenMsg(%q, %v) = msg[2] = 0x%02x; want 0x0c", data, ecLevel, msg[2])
	}
	if msg[13] != 0x10 {
		t.Errorf("GenMsg(%q, %v) = msg[13] = 0x%02x; want 0x10", data, ecLevel, msg[13])
	}
	if msg[14] != 0xec {
		t.Errorf("GenMsg(%q, %v) = msg[14] = 0x%02x; want 0x1e", data, ecLevel, msg[14])
	}
	if msg[15] != 0x11 {
		t.Errorf("GenMsg(%q, %v) = msg[15] = 0x%02x; want 0x11", data, ecLevel, msg[15])
	}
}

func TestSplitMsgToBlocks(t *testing.T) {
	tests := []struct {
		data    string
		ecLevel qr.ErrorCorrectionLevel
	}{
		{data: "123, Hello!", ecLevel: qr.NewErrorCorrectionLevel(qr.Low)},
		{data: "123, Hello!", ecLevel: qr.NewErrorCorrectionLevel(qr.Medium)},
		{data: "123, Hello!", ecLevel: qr.NewErrorCorrectionLevel(qr.Quartile)},
		{data: "123, Hello!", ecLevel: qr.NewErrorCorrectionLevel(qr.High)},
	}
	for _, tt := range tests {
		data := tt.data
		ecLevel := tt.ecLevel
		msg := qr.GenMsg(data, ecLevel)
		dataBlocks, parityBlocks, err := qr.SplitMsgToBlocks(msg, ecLevel)
		if err != nil {
			t.Fatalf("SplitMsgToBlocks(%v) returned error: %v", ecLevel, err)
		}
		if len(dataBlocks) != len(ecLevel.DataBlockLens()) {
			t.Errorf("SplitMsgToBlocks(%v) = len(dataBlocks) = %d; want %d", ecLevel, len(dataBlocks), len(ecLevel.DataBlockLens()))
		}
		for i, block := range dataBlocks {
			if len(block) != ecLevel.DataBlockLens()[i] {
				t.Errorf("SplitMsgToBlocks(%v) = len(dataBlocks[%d]) = %d; want %d", ecLevel, i, len(block), ecLevel.DataBlockLens()[i])
			}
		}
		if len(parityBlocks) != len(ecLevel.DataBlockLens()) {
			t.Errorf("SplitMsgToBlocks(%v) = len(parityBlocks) = %d; want %d", ecLevel, len(parityBlocks), len(ecLevel.DataBlockLens()))
		}
		for i, block := range parityBlocks {
			if len(block) != ecLevel.ParityLen() {
				t.Errorf("SplitMsgToBlocks(%v) = len(parityBlocks[%d]) = %d; want %d", ecLevel, i, len(block), ecLevel.ParityLen())
			}
		}
	}
}
