package bitio

import (
	"testing"

	"github.com/stretchr/testify/suite"
)

type ReaderTestSuite struct {
	suite.Suite
}

func TestReader(t *testing.T) {
	suite.Run(t, new(ReaderTestSuite))
}

func (s *ReaderTestSuite) TestReadBits() {
	s.Run("should read fields least significant bit first across byte boundaries", func() {
		r := NewReader([]byte{0b1010_1101, 0b0000_0011})

		s.Equal(uint32(0b101), r.ReadBits(3))
		s.Equal(uint32(0b1_0101), r.ReadBits(5))
		s.Equal(uint32(0b11), r.ReadBits(2))
		s.NoError(r.Err())
	})

	s.Run("should read 32 bits at an unaligned offset near the end", func() {
		r := NewReader([]byte{0xFF, 0x78, 0x56, 0x34, 0x12})
		r.ReadBits(8)

		s.Equal(uint32(0x12345678), r.ReadBits(32))
		s.Zero(r.BitsLeft())
	})

	s.Run("should stick to the first error and return zeros", func() {
		r := NewReader([]byte{0xFF})

		s.Equal(uint32(0), r.ReadBits(9))
		s.Require().ErrorIs(r.Err(), ErrOverflow)
		s.Equal(uint32(0), r.ReadBits(1))
		s.Empty(r.ReadString())
		s.ErrorIs(r.Err(), ErrOverflow)
	})

	s.Run("should reject more than 32 bits", func() {
		r := NewReader(make([]byte, 8))

		r.ReadBits(33)
		s.ErrorIs(r.Err(), ErrBitCount)
	})
}

func (s *ReaderTestSuite) TestBitHelpers() {
	s.Run("should decode a signed value", func() {
		r := NewReader([]byte{0b0000_1011})

		s.Equal(int32(-5), r.ReadSBits(4))
	})

	s.Run("should decode a bit coord with integer and fraction", func() {
		r := NewReader([]byte{0b0000_1111, 0b0000_0000, 0b0000_0010})

		s.InDelta(float32(-1.5), r.ReadBitCoord(), 1e-6)
		s.NoError(r.Err())
	})

	s.Run("should return zero for an absent coord", func() {
		r := NewReader([]byte{0})

		s.Zero(r.ReadBitCoord())
		s.Equal(uint(2), r.BitPos())
	})

	s.Run("should read a bit string and realign to the next byte", func() {
		r := NewReader([]byte{'h', 'i', 0, 0x01, 0x7F})

		s.Equal("hi", r.ReadBitString())
		s.True(r.ReadBit())
		r.EndBits()
		s.Equal(uint8(0x7F), r.ReadUint8())
		s.NoError(r.Err())
	})
}

func (s *ReaderTestSuite) TestByteReads() {
	s.Run("should read little endian fields and strings", func() {
		r := NewReader([]byte{
			0x01, 0x34, 0x12, 0x78, 0x56, 0x34, 0x12,
			'd', 'e', '_', 'd', 'u', 's', 't', '2', 0,
			0x00, 0x00, 0x80, 0x3F,
		})

		s.Equal(uint8(1), r.ReadUint8())
		s.Equal(uint16(0x1234), r.ReadUint16())
		s.Equal(uint32(0x12345678), r.ReadUint32())
		s.Equal("de_dust2", r.ReadString())
		s.InDelta(float32(1), r.ReadFloat32(), 1e-6)
		s.Zero(r.BytesLeft())
		s.NoError(r.Err())
	})

	s.Run("should refuse byte reads while unaligned", func() {
		r := NewReader([]byte{0, 0})
		r.ReadBit()

		r.ReadUint8()
		s.ErrorIs(r.Err(), ErrUnaligned)
	})

	s.Run("should end an unterminated string at the end of the buffer", func() {
		r := NewReader([]byte{'a', 'b'})

		s.Equal("ab", r.ReadString())
		s.NoError(r.Err())
	})
}
