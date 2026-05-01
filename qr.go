package qr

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
