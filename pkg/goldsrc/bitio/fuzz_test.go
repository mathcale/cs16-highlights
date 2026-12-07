package bitio

import "testing"

func FuzzReader(f *testing.F) {
	f.Add([]byte{}, []byte{1, 8, 12, 33, 0, 5})
	f.Add([]byte{0x0F, 0x00, 0x02, 'h', 'i', 0}, []byte{2, 3, 4, 7, 9, 10, 11})
	f.Add([]byte{0xFF, 0x78, 0x56, 0x34, 0x12}, []byte{0, 1, 6, 13, 14})

	f.Fuzz(func(t *testing.T, buf, ops []byte) {
		r := NewReader(buf)
		for _, op := range ops {
			before := r.BitPos()
			apply(r, op)

			if r.BitPos() < before {
				t.Fatalf("cursor moved backwards: %d -> %d", before, r.BitPos())
			}

			if r.BitPos() > uint(len(buf))*8 {
				t.Fatalf("cursor past end: %d > %d", r.BitPos(), len(buf)*8)
			}
		}
	})
}

func apply(r *Reader, op byte) {
	n := uint(op >> 4)
	switch op & 0x0F {
	case 0:
		r.ReadBits(n * 3)
	case 1:
		r.ReadBit()
	case 2:
		r.ReadSBits(n + 1)
	case 3:
		r.ReadBitCoord()
	case 4:
		r.ReadBitVec3Coord()
	case 5:
		r.ReadBitAngle(n + 1)
	case 6:
		r.ReadBitString()
	case 7:
		r.ReadBitBytes(int(n))
	case 8:
		r.EndBits()
	case 9:
		r.ReadString()
	case 10:
		r.ReadUint32()
	case 11:
		r.ReadInt16()
	case 12:
		r.ReadBytes(int(n))
	case 13:
		r.ReadFloat32()
	case 14:
		r.ReadHiresAngle()
	default:
		r.ReadUint8()
	}
}
