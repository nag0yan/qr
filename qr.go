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
