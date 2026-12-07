package delta

import (
	"errors"
	"fmt"
	"math"
	"math/bits"

	"github.com/mathcale/cs16-highlights/pkg/goldsrc/bitio"
)

// Field type flags, as sent in the flags field of a delta description.
const (
	TypeByte          uint32 = 1 << 0
	TypeShort         uint32 = 1 << 1
	TypeFloat         uint32 = 1 << 2
	TypeInteger       uint32 = 1 << 3
	TypeAngle         uint32 = 1 << 4
	TypeTimeWindow8   uint32 = 1 << 5
	TypeTimeWindowBig uint32 = 1 << 6
	TypeString        uint32 = 1 << 7
	// TypeSigned is the GoldSrc sign modifier: the field is a sign bit and bits-1 magnitude
	// bits.
	TypeSigned uint32 = 1 << 31
)

// MaxFields bounds the number of fields of a description. The mask holds at most 7 bytes, so
// no field past index 55 can ever be present on the wire.
const MaxFields = 64

const (
	maxMaskBytes = 7
	maxFieldBits = 32
)

var (
	ErrTooManyFields = errors.New("delta: too many fields")
	ErrFieldBits     = errors.New("delta: field bit count out of range")
	ErrNilDesc       = errors.New("delta: no description")
)

type kind uint8

const (
	kindNone kind = iota
	kindInt
	kindFloat
	kindAngle
	kindTime8
	kindTimeBig
	kindString
)

// Field is one entry of a Description, as the server sent it.
type Field struct {
	Name  string
	Flags uint32
	// Offset and Size are the byte position in the server's C struct. They are informational.
	Offset uint32
	Size   uint32
	// Bits is the significant bit count on the wire.
	Bits uint32
	// Multiplier is the pre-multiplier: floats are read as raw / Multiplier.
	Multiplier float32
	// PostMultiplier is applied after the division.
	PostMultiplier float32
}

type plan struct {
	kind   kind
	signed bool
	bits   uint8
	mult   float32
	post   float32
}

// Description is a named, ordered field table. Build one with Registry.Define or
// Registry.ReadDescription; it is immutable afterwards.
type Description struct {
	Name   string
	Fields []Field
	plan   []plan
}

// Values holds the decoded value of every field of one description, indexed by field number.
// Numeric fields (including angles and times) are in Num, string fields in Str.
type Values struct {
	Num [MaxFields]float64
	Str [MaxFields]string
}

// NewDescription validates fields and builds the decoding plan.
func NewDescription(name string, fields []Field) (*Description, error) {
	if len(fields) > MaxFields {
		return nil, fmt.Errorf("%w: %s has %d", ErrTooManyFields, name, len(fields))
	}

	d := &Description{Name: name, Fields: fields, plan: make([]plan, len(fields))}
	for i := range fields {
		f := &fields[i]
		if f.Bits > maxFieldBits {
			return nil, fmt.Errorf("%w: %s.%s has %d bits", ErrFieldBits, name, f.Name, f.Bits)
		}

		p := plan{
			kind:   kindOf(f.Flags),
			signed: f.Flags&TypeSigned != 0,
			bits:   uint8(f.Bits),
			mult:   f.Multiplier,
			post:   f.PostMultiplier,
		}
		if p.mult == 0 {
			p.mult = 1
		}

		if p.post == 0 {
			p.post = 1
		}

		d.plan[i] = p
	}

	return d, nil
}

// kindOf checks the flags in the engine's order. A field without a known type consumes no bits.
func kindOf(flags uint32) kind {
	switch {
	case flags&(TypeByte|TypeShort|TypeInteger) != 0:
		return kindInt
	case flags&TypeFloat != 0:
		return kindFloat
	case flags&TypeAngle != 0:
		return kindAngle
	case flags&TypeTimeWindow8 != 0:
		return kindTime8
	case flags&TypeTimeWindowBig != 0:
		return kindTimeBig
	case flags&TypeString != 0:
		return kindString
	}

	return kindNone
}

// NumFields reports the number of fields.
func (d *Description) NumFields() int { return len(d.plan) }

// FieldIndex returns the index of the named field, or -1.
func (d *Description) FieldIndex(name string) int {
	for i := range d.Fields {
		if d.Fields[i].Name == name {
			return i
		}
	}

	return -1
}

func readMask(r *bitio.Reader) uint64 {
	n := r.ReadBits(3)

	var m uint64
	for i := uint32(0); i < n && i < maxMaskBytes; i++ {
		m |= uint64(r.ReadBits(8)) << (8 * i)
	}

	return m
}

// Skip consumes one delta of this description without storing the values. Mask bits for
// fields the description does not have are ignored, as the engine does.
func (d *Description) Skip(r *bitio.Reader) error {
	if d == nil {
		return ErrNilDesc
	}

	m := readMask(r)
	for m != 0 {
		i := bits.TrailingZeros64(m)
		m &= m - 1

		if i >= len(d.plan) {
			break
		}

		p := &d.plan[i]
		if p.kind == kindString {
			skipBitString(r)
		} else {
			r.ReadBits(uint(p.bits))
		}
	}

	return r.Err()
}

func skipBitString(r *bitio.Reader) {
	for r.Err() == nil && r.ReadBits(8) != 0 {
	}
}

// Decode reads one delta into to. Fields absent from the delta keep their value from from; a
// nil from stands for an all-zero state, and from may be the same pointer as to. timebase is
// the time the time window fields are relative to.
func (d *Description) Decode(r *bitio.Reader, from, to *Values, timebase float64) error {
	if d == nil {
		return ErrNilDesc
	}

	m := readMask(r)
	for i := range d.plan {
		if i < maxMaskBytes*8 && m>>uint(i)&1 == 1 {
			d.readField(r, &d.plan[i], to, i, timebase)

			continue
		}

		switch {
		case from == nil:
			to.Num[i], to.Str[i] = 0, ""
		case from != to:
			to.Num[i], to.Str[i] = from.Num[i], from.Str[i]
		}
	}

	return r.Err()
}

func (d *Description) readField(r *bitio.Reader, p *plan, to *Values, i int, timebase float64) {
	n := uint(p.bits)
	switch p.kind {
	case kindInt:
		v := float64(readNumber(r, n, p.signed))
		if p.post != 1 {
			v *= float64(p.post)
		}

		to.Num[i] = v
	case kindFloat:
		v := float64(readNumber(r, n, p.signed))
		if p.mult != 1 {
			v /= float64(p.mult)
		}

		if p.post != 1 {
			v *= float64(p.post)
		}

		to.Num[i] = v
	case kindAngle:
		to.Num[i] = float64(r.ReadBits(n)) * (360 / math.Exp2(float64(n)))
	case kindTime8:
		to.Num[i] = (timebase*100 - float64(readNumber(r, n, true))) / 100
	case kindTimeBig:
		m := float64(p.mult)
		to.Num[i] = (timebase*m - float64(readNumber(r, n, true))) / m
	case kindString:
		to.Str[i] = r.ReadBitString()
	case kindNone:
	}
}

func readNumber(r *bitio.Reader, n uint, signed bool) int64 {
	if n == 0 {
		return 0
	}

	if !signed {
		return int64(r.ReadBits(n))
	}

	return int64(r.ReadSBits(n))
}
