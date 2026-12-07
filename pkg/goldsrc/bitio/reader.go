// Package bitio reads GoldSrc network message buffers. The engine writes them with byte-level
// fields (MSG_WriteByte, MSG_WriteString, ...) and with bit-packed sections (MSG_StartBitWriting
// ... MSG_EndBitWriting). Bits are packed least significant bit first. A Reader tracks one bit
// cursor for both kinds of read: byte reads are only valid while the cursor is byte aligned,
// and EndBits moves the cursor to the next byte boundary like MSG_EndBitReading.
package bitio

import (
	"encoding/binary"
	"errors"
	"math"
)

var (
	ErrOverflow  = errors.New("bitio: read past end of buffer")
	ErrUnaligned = errors.New("bitio: byte read while not byte aligned")
	ErrBitCount  = errors.New("bitio: bit count out of range")
)

// Reader never panics on malformed input. The first failure is sticky: every later read
// returns zero values and Err reports it, so decoders can read a whole message and check once.
type Reader struct {
	buf []byte
	pos uint
	end uint
	err error
}

// NewReader reads buf from its first bit.
func NewReader(buf []byte) *Reader {
	return &Reader{buf: buf, end: uint(len(buf)) * 8}
}

// Reset reuses the reader for buf and clears any error.
func (r *Reader) Reset(buf []byte) {
	r.buf, r.pos, r.end, r.err = buf, 0, uint(len(buf))*8, nil
}

// Err returns the first failure, or nil.
func (r *Reader) Err() error { return r.err }

// BitPos is the number of bits consumed.
func (r *Reader) BitPos() uint { return r.pos }

// BitsLeft is the number of unread bits.
func (r *Reader) BitsLeft() uint {
	if r.pos >= r.end {
		return 0
	}

	return r.end - r.pos
}

// BytePos is the index of the next whole byte, rounding a partial byte up.
func (r *Reader) BytePos() int { return int((r.pos + 7) / 8) }

// BytesLeft is the number of whole bytes after BytePos.
func (r *Reader) BytesLeft() int {
	p := r.BytePos()
	if p >= len(r.buf) {
		return 0
	}

	return len(r.buf) - p
}

// Aligned reports whether the cursor is on a byte boundary.
func (r *Reader) Aligned() bool { return r.pos%8 == 0 }

func (r *Reader) fail(err error) {
	if r.err == nil {
		r.err = err
	}

	r.pos = r.end
}

// ReadBits reads n (0..32) bits as an unsigned value.
func (r *Reader) ReadBits(n uint) uint32 {
	if n > 32 {
		r.fail(ErrBitCount)

		return 0
	}

	if r.err != nil || n == 0 {
		return 0
	}

	if r.pos+n > r.end {
		r.fail(ErrOverflow)

		return 0
	}

	var v uint64

	byteIdx := r.pos / 8
	shift := r.pos % 8
	need := (shift + n + 7) / 8

	if byteIdx+8 <= uint(len(r.buf)) {
		v = binary.LittleEndian.Uint64(r.buf[byteIdx:])
	} else {
		for i := uint(0); i < need; i++ {
			v |= uint64(r.buf[byteIdx+i]) << (8 * i)
		}
	}

	r.pos += n

	return uint32((v >> shift) & (1<<n - 1))
}

// ReadBit reads one bit as a bool.
func (r *Reader) ReadBit() bool { return r.ReadBits(1) == 1 }

// ReadSBits reads a sign bit followed by n-1 magnitude bits (MSG_ReadSBits).
func (r *Reader) ReadSBits(n uint) int32 {
	if n == 0 {
		r.fail(ErrBitCount)

		return 0
	}

	neg := r.ReadBit()

	v := int32(r.ReadBits(n - 1))
	if neg {
		return -v
	}

	return v
}

// ReadBitCoord mirrors MSG_ReadBitCoord: int and fraction flags, a sign bit, 12 integer bits
// and 3 fraction bits (1/8 units).
func (r *Reader) ReadBitCoord() float32 {
	hasInt := r.ReadBit()

	hasFrac := r.ReadBit()
	if !hasInt && !hasFrac {
		return 0
	}

	neg := r.ReadBit()

	var iv, fv uint32
	if hasInt {
		iv = r.ReadBits(12)
	}

	if hasFrac {
		fv = r.ReadBits(3)
	}

	v := float32(iv) + float32(fv)/8
	if neg {
		return -v
	}

	return v
}

// ReadBitVec3Coord mirrors MSG_ReadBitVec3Coord: three presence bits, then each present axis.
func (r *Reader) ReadBitVec3Coord() [3]float32 {
	present := [3]bool{r.ReadBit(), r.ReadBit(), r.ReadBit()}

	var out [3]float32

	for i, ok := range present {
		if ok {
			out[i] = r.ReadBitCoord()
		}
	}

	return out
}

// ReadBitAngle mirrors MSG_ReadBitAngle.
func (r *Reader) ReadBitAngle(n uint) float32 {
	if n == 0 || n > 32 {
		r.fail(ErrBitCount)

		return 0
	}

	return float32(float64(r.ReadBits(n)) * 360 / math.Exp2(float64(n)))
}

// ReadBitString reads bytes as 8-bit groups until a zero byte (MSG_ReadBitString).
func (r *Reader) ReadBitString() string {
	var b []byte

	for r.err == nil {
		c := byte(r.ReadBits(8))
		if c == 0 {
			break
		}

		b = append(b, c)
	}

	return string(b)
}

// ReadBitBytes reads n whole bytes from the bit stream (MSG_ReadBitData).
func (r *Reader) ReadBitBytes(n int) []byte {
	if n < 0 || uint(n)*8 > r.BitsLeft() {
		r.fail(ErrOverflow)

		return nil
	}

	out := make([]byte, n)
	for i := range out {
		out[i] = byte(r.ReadBits(8))
	}

	return out
}

// EndBits ends a bit-packed section and moves to the next byte boundary.
func (r *Reader) EndBits() {
	if r.err != nil {
		return
	}

	r.pos = (r.pos + 7) &^ 7
	if r.pos > r.end {
		r.pos = r.end
	}
}

func (r *Reader) take(n int) []byte {
	if r.err != nil {
		return nil
	}

	if !r.Aligned() {
		r.fail(ErrUnaligned)

		return nil
	}

	start := r.pos / 8
	if n < 0 || start+uint(n) > uint(len(r.buf)) {
		r.fail(ErrOverflow)

		return nil
	}

	r.pos += uint(n) * 8

	return r.buf[start : start+uint(n)]
}

// ReadBytes returns a slice of the underlying buffer. Copy it if it must outlive the buffer.
func (r *Reader) ReadBytes(n int) []byte { return r.take(n) }

// Skip consumes n whole bytes.
func (r *Reader) Skip(n int) { r.take(n) }

// ReadUint8 mirrors MSG_ReadByte.
func (r *Reader) ReadUint8() uint8 {
	b := r.take(1)
	if b == nil {
		return 0
	}

	return b[0]
}

// ReadInt8 mirrors MSG_ReadChar.
func (r *Reader) ReadInt8() int8 { return int8(r.ReadUint8()) }

// ReadUint16 reads a little endian uint16.
func (r *Reader) ReadUint16() uint16 {
	b := r.take(2)
	if b == nil {
		return 0
	}

	return binary.LittleEndian.Uint16(b)
}

// ReadInt16 mirrors MSG_ReadShort.
func (r *Reader) ReadInt16() int16 { return int16(r.ReadUint16()) }

// ReadUint32 reads a little endian uint32.
func (r *Reader) ReadUint32() uint32 {
	b := r.take(4)
	if b == nil {
		return 0
	}

	return binary.LittleEndian.Uint32(b)
}

// ReadInt32 mirrors MSG_ReadLong.
func (r *Reader) ReadInt32() int32 { return int32(r.ReadUint32()) }

// ReadFloat32 mirrors MSG_ReadFloat.
func (r *Reader) ReadFloat32() float32 { return math.Float32frombits(r.ReadUint32()) }

// ReadString reads a zero-terminated string (MSG_ReadString). A missing terminator at the end
// of the buffer ends the string, as the engine does.
func (r *Reader) ReadString() string {
	if r.err != nil {
		return ""
	}

	if !r.Aligned() {
		r.fail(ErrUnaligned)

		return ""
	}

	start := r.pos / 8

	rest := r.buf[start:]
	for i, c := range rest {
		if c == 0 {
			r.pos += uint(i+1) * 8

			return string(rest[:i])
		}
	}

	r.pos = r.end

	return string(rest)
}

// ReadCoord mirrors MSG_ReadCoord (int16 in 1/8 units).
func (r *Reader) ReadCoord() float32 { return float32(r.ReadInt16()) / 8 }

// ReadAngle mirrors MSG_ReadAngle (one byte, 360/256 degrees).
func (r *Reader) ReadAngle() float32 { return float32(r.ReadInt8()) * (360.0 / 256) }

// ReadHiresAngle mirrors MSG_ReadHiresAngle (int16, 360/65536 degrees).
func (r *Reader) ReadHiresAngle() float32 { return float32(r.ReadInt16()) * (360.0 / 65536) }
