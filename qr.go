package qr

import (
	"fmt"

	"github.com/nag0yan/qr/gf"
)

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

func (bb *BitBuffer) Bytes() []byte {
	return bb.buffer
}

type ErrorCorrectionLevel struct {
	level  int
	msgLen int
}

const (
	Low      = 0
	Medium   = 1
	Quartile = 2
	High     = 3
)

func NewErrorCorrectionLevel(level int) ErrorCorrectionLevel {
	switch level {
	case Low:
		return ErrorCorrectionLevel{level: Low, msgLen: 271}
	case Medium:
		return ErrorCorrectionLevel{level: Medium, msgLen: 213}
	case Quartile:
		return ErrorCorrectionLevel{level: Quartile, msgLen: 151}
	case High:
		return ErrorCorrectionLevel{level: High, msgLen: 119}
	default:
		panic("invalid error correction level")
	}
}

func (e ErrorCorrectionLevel) MsgLen() int {
	return e.msgLen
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
	// Add padding bits to total msg length
	totalBits := 8 * ecLevel.MsgLen()
	for bb.bitlen < totalBits {
		bb.WriteBits(0xec, 8)
		if bb.bitlen < totalBits {
			bb.WriteBits(0x11, 8)
		}
	}

	return bb.Bytes()
}

func SplitMsgToBlocks(msg []byte) (dataBlocks [][]byte, parityBlocks [][]byte, err error) {
	// For version 10 and Medium error correction level, we have 2 blocks of 53 data codewords and 2 blocks of 54 data codewords.
	dataBlocks = make([][]byte, 4)
	dataBlocks[0] = msg[:53]
	dataBlocks[1] = msg[53 : 2*53]
	dataBlocks[2] = msg[2*53 : 2*53+54]
	dataBlocks[3] = msg[2*53+54 : 2*53+54+54]

	parityBlocks = make([][]byte, 4)
	for i := 0; i < 4; i++ {
		intData := bytesArrayToIntArray(dataBlocks[i])
		parity, err := gf.CalcParity(intData, 13)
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
