// qr is a Go package for generating QR codes. It supports QR code version 10 with all four error correction levels (L, M, Q, H). The package provides functions to generate the message bytes for a given data string and error correction level.
// https://kikakurui.com/x0/X0510-2018-01.html is used as a reference for the implementation.
package qr

import (
	"fmt"

	"github.com/nag0yan/qr/gf"
)

// BitBuffer is a helper struct for building the message bytes. It allows writing bits to a buffer and keeps track of the total number of bits written.
type BitBuffer struct {
	buffer []byte
	bitlen int
}

// WriteBits writes the most significant n bits of value into the buffer.
func (bb *BitBuffer) WriteBits(value int, n int) {
	for i := n - 1; i >= 0; i-- {
		bit := byte((value >> i) & 1)
		byteIndex := bb.bitlen / 8
		bitIndex := 7 - (bb.bitlen % 8)

		if byteIndex >= len(bb.buffer) {
			bb.buffer = append(bb.buffer, 0)
		}

		bb.buffer[byteIndex] |= (bit << bitIndex)

		bb.bitlen++
	}
}

// Bytes returns the byte slice containing the bits written to the buffer.
func (bb *BitBuffer) Bytes() []byte {
	return bb.buffer
}

// ErrorCorrectionLevel represents the error correction level for the QR code. It contains the level, total message length, parity length, and data block lengths for the specified error correction level.
type ErrorCorrectionLevel struct {
	level         int
	msgLen        int
	parityLen     int
	dataBlockLens []int
}

const (
	Low      = 0
	Medium   = 1
	Quartile = 2
	High     = 3
)

// NewErrorCorrectionLevel creates a new ErrorCorrectionLevel struct based on the specified level. It returns the corresponding message length, parity length, and data block lengths for the given error correction level.
func NewErrorCorrectionLevel(level int) ErrorCorrectionLevel {
	switch level {
	case Low:
		return ErrorCorrectionLevel{level: Low, msgLen: 274, parityLen: 18, dataBlockLens: []int{68, 68, 69, 69}}
	case Medium:
		return ErrorCorrectionLevel{level: Medium, msgLen: 216, parityLen: 26, dataBlockLens: []int{43, 43, 43, 43, 44}}
	case Quartile:
		return ErrorCorrectionLevel{level: Quartile, msgLen: 154, parityLen: 24, dataBlockLens: []int{19, 19, 19, 19, 19, 19, 20, 20}}
	case High:
		return ErrorCorrectionLevel{level: High, msgLen: 122, parityLen: 28, dataBlockLens: []int{15, 15, 15, 15, 15, 15, 16, 16}}
	default:
		panic("invalid error correction level")
	}
}

func (ecl ErrorCorrectionLevel) MsgLen() int {
	return ecl.msgLen
}

func (ecl ErrorCorrectionLevel) ParityLen() int {
	return ecl.parityLen
}

func (ecl ErrorCorrectionLevel) DataBlockLens() []int {
	return ecl.dataBlockLens
}

// GenMsg generates the message bytes for the given data string. Supports only qr code version 10 only.
func GenMsg(data string, ecLevel ErrorCorrectionLevel) []byte {
	bb := &BitBuffer{}
	// Add mode indicator for byte mode (0100)
	bb.WriteBits(0x4, 4)
	// Add character count (16 bits for byte mode in version 10)
	bb.WriteBits(len(data), 16)
	// Add data bytes
	for i := 0; i < len(data); i++ {
		bb.WriteBits(int(data[i]), 8)
	}
	// Add terminator (0000)
	bb.WriteBits(0, 4)
	// Add padding bits 11101100 and 00010001 alternately until the total length in bits reaches the required message length.
	totalBits := 8 * ecLevel.MsgLen()
	for bb.bitlen < totalBits {
		bb.WriteBits(0xec, 8)
		if bb.bitlen < totalBits {
			bb.WriteBits(0x11, 8)
		}
	}

	return bb.Bytes()
}

// SplitMsgToBlocks splits the message bytes into data blocks and parity blocks based on the specified error correction level. It returns the data blocks, parity blocks, and any error encountered during the parity calculation.
func SplitMsgToBlocks(msg []byte, ecLevel ErrorCorrectionLevel) (dataBlocks [][]byte, parityBlocks [][]byte, err error) {
	dataBlocks = make([][]byte, len(ecLevel.DataBlockLens()))
	for i, l := range ecLevel.DataBlockLens() {
		dataBlocks[i] = msg[:l]
		msg = msg[l:]
	}

	parityBlocks = make([][]byte, len(ecLevel.DataBlockLens()))
	for i := 0; i < len(ecLevel.DataBlockLens()); i++ {
		intData := bytesArrayToIntArray(dataBlocks[i])
		parity, err := gf.CalcParity(intData, ecLevel.ParityLen())
		if err != nil {
			return nil, nil, fmt.Errorf("error calculating parity for block %d: %v", i, err)
		}
		parityBlocks[i] = intArrayToBytesArray(parity)
	}

	return dataBlocks, parityBlocks, nil
}

func bytesArrayToIntArray(data []byte) []int {
	intData := make([]int, len(data))
	for i := 0; i < len(data); i++ {
		intData[i] = int(data[i])
	}
	return intData
}

func intArrayToBytesArray(data []int) []byte {
	byteData := make([]byte, len(data))
	for i := 0; i < len(data); i++ {
		byteData[i] = byte(data[i])
	}
	return byteData
}
