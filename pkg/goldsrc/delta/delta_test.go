package delta

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/mathcale/cs16-highlights/pkg/goldsrc/bitio"
)

type bitWriter struct {
	buf  []byte
	nbit uint
}

func (w *bitWriter) bits(v uint32, n uint) {
	for i := uint(0); i < n; i++ {
		if w.nbit%8 == 0 {
			w.buf = append(w.buf, 0)
		}

		if v>>i&1 == 1 {
			w.buf[len(w.buf)-1] |= 1 << (w.nbit % 8)
		}

		w.nbit++
	}
}

func (w *bitWriter) sbits(v int32, n uint) {
	if v < 0 {
		w.bits(1, 1)
		w.bits(uint32(-v), n-1)

		return
	}

	w.bits(0, 1)
	w.bits(uint32(v), n-1)
}

func (w *bitWriter) str(s string) {
	for i := 0; i < len(s); i++ {
		w.bits(uint32(s[i]), 8)
	}

	w.bits(0, 8)
}

func (w *bitWriter) mask(m uint64) {
	n := uint(0)
	for x := m; x != 0; x >>= 8 {
		n++
	}

	w.bits(uint32(n), 3)

	for i := uint(0); i < n; i++ {
		w.bits(uint32(m>>(8*i))&0xff, 8)
	}
}

type DeltaSuite struct{ suite.Suite }

func TestDeltaSuite(t *testing.T) { suite.Run(t, new(DeltaSuite)) }

func (s *DeltaSuite) description() *Description {
	s.T().Helper()

	d, err := NewDescription("test", []Field{
		{Name: "u", Flags: TypeInteger, Bits: 10},
		{Name: "s", Flags: TypeInteger | TypeSigned, Bits: 9},
		{Name: "f", Flags: TypeFloat, Bits: 16, Multiplier: 8},
		{Name: "a", Flags: TypeAngle, Bits: 8},
		{Name: "t", Flags: TypeTimeWindow8, Bits: 8},
		{Name: "n", Flags: TypeString, Bits: 8},
		{Name: "p", Flags: TypeInteger, Bits: 4, PostMultiplier: 2},
	})
	s.Require().NoError(err)

	return d
}

func (s *DeltaSuite) encode(w *bitWriter) {
	w.mask(0b1111111)
	w.bits(1000, 10)
	w.sbits(-100, 9)
	w.bits(80, 16)
	w.bits(64, 8)
	w.sbits(50, 8)
	w.str("hi")
	w.bits(3, 4)
}

func (s *DeltaSuite) TestDecode() {
	d := s.description()

	s.Run("should decode every field kind", func() {
		var w bitWriter
		s.encode(&w)

		var v Values
		s.Require().NoError(d.Decode(bitio.NewReader(w.buf), nil, &v, 10))
		s.InDelta(1000, v.Num[0], 1e-9)
		s.InDelta(-100, v.Num[1], 1e-9)
		s.InDelta(10, v.Num[2], 1e-9)
		s.InDelta(90, v.Num[3], 1e-9)
		s.InDelta(9.5, v.Num[4], 1e-9)
		s.Equal("hi", v.Str[5])
		s.InDelta(6, v.Num[6], 1e-9)
	})

	s.Run("should keep the previous value of absent fields", func() {
		var w bitWriter
		w.mask(0b10)
		w.sbits(7, 9)

		from := Values{}
		from.Num[0], from.Str[5] = 42, "old"

		var to Values
		s.Require().NoError(d.Decode(bitio.NewReader(w.buf), &from, &to, 0))
		s.InDelta(42, to.Num[0], 1e-9)
		s.InDelta(7, to.Num[1], 1e-9)
		s.Equal("old", to.Str[5])
	})

	s.Run("should decode in place when from is to", func() {
		var w bitWriter
		w.mask(1)
		w.bits(5, 10)

		v := Values{}
		v.Num[1] = 3
		s.Require().NoError(d.Decode(bitio.NewReader(w.buf), &v, &v, 0))
		s.InDelta(5, v.Num[0], 1e-9)
		s.InDelta(3, v.Num[1], 1e-9)
	})

	s.Run("should zero absent fields without a previous state", func() {
		var w bitWriter
		w.mask(0)

		to := Values{}
		to.Num[2], to.Str[5] = 9, "x"
		s.Require().NoError(d.Decode(bitio.NewReader(w.buf), nil, &to, 0))
		s.Zero(to.Num[2])
		s.Empty(to.Str[5])
	})

	s.Run("should fail on truncated input", func() {
		var w bitWriter
		s.encode(&w)

		var v Values
		s.Error(d.Decode(bitio.NewReader(w.buf[:4]), nil, &v, 0))
	})

	s.Run("should reject a nil description", func() {
		var d *Description
		s.Require().ErrorIs(d.Decode(bitio.NewReader(nil), nil, &Values{}, 0), ErrNilDesc)
		s.Require().ErrorIs(d.Skip(bitio.NewReader(nil)), ErrNilDesc)
	})
}

func (s *DeltaSuite) TestSkip() {
	d := s.description()

	s.Run("should consume exactly the bits Decode consumes", func() {
		for _, m := range []uint64{0, 1, 0b100000, 0b1010101, 0b1111111, 1 << 40} {
			var w bitWriter
			w.mask(m)

			for i := 0; i < d.NumFields(); i++ {
				if m>>uint(i)&1 == 0 {
					continue
				}

				if i == 5 {
					w.str("abc")
				} else {
					w.bits(1, uint(d.Fields[i].Bits))
				}
			}

			w.bits(0b101, 3)
			a, b := bitio.NewReader(w.buf), bitio.NewReader(w.buf)
			s.Require().NoError(d.Skip(a))
			s.Require().NoError(d.Decode(b, nil, &Values{}, 0))
			s.Equal(b.BitPos(), a.BitPos(), "mask %b", m)
		}
	})

	s.Run("should fail on truncated input", func() {
		s.Error(d.Skip(bitio.NewReader([]byte{0b00001001})))
	})
}

func (s *DeltaSuite) TestNewDescription() {
	s.Run("should reject more than 64 fields", func() {
		_, err := NewDescription("x", make([]Field, MaxFields+1))
		s.ErrorIs(err, ErrTooManyFields)
	})

	s.Run("should reject fields wider than 32 bits", func() {
		_, err := NewDescription("x", []Field{{Name: "a", Flags: TypeInteger, Bits: 33}})
		s.ErrorIs(err, ErrFieldBits)
	})

	s.Run("should find fields by name", func() {
		d := s.description()
		s.Equal(3, d.FieldIndex("a"))
		s.Equal(-1, d.FieldIndex("nope"))
		s.Equal(7, d.NumFields())
	})
}

func (s *DeltaSuite) TestRegistry() {
	s.Run("should know the meta description", func() {
		g := NewRegistry()
		s.Same(Meta, g.Lookup(MetaName))
		s.Equal(1, g.Len())
	})

	s.Run("should read a description round trip", func() {
		var w bitWriter

		field := func(flags uint32, name string, bits uint32, mult float32) {
			w.mask(0b1111111)
			w.bits(flags, 32)
			w.str(name)
			w.bits(0, 16)
			w.bits(4, 8)
			w.bits(bits, 8)
			w.bits(uint32(int32(mult*4000)), 32)
			w.bits(uint32(int32(1*4000)), 32)
		}
		field(TypeInteger, "a", 12, 1)
		field(TypeFloat|TypeSigned, "b", 16, 8)

		g := NewRegistry()
		d, err := g.ReadDescription(bitio.NewReader(w.buf), "thing", 2)
		s.Require().NoError(err)
		s.Same(d, g.Lookup("thing"))
		s.Equal(2, d.NumFields())
		s.Equal("b", d.Fields[1].Name)
		s.Equal(uint32(16), d.Fields[1].Bits)
		s.InDelta(8, d.Fields[1].Multiplier, 1e-6)
	})

	s.Run("should fail on truncated descriptions", func() {
		_, err := NewRegistry().ReadDescription(bitio.NewReader([]byte{0x01}), "x", 3)
		s.Error(err)
	})
}

func FuzzDecode(f *testing.F) {
	f.Add([]byte{0x07, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff})
	f.Add([]byte{})

	d, err := NewDescription("fuzz", []Field{
		{Name: "a", Flags: TypeInteger, Bits: 32},
		{Name: "b", Flags: TypeString, Bits: 8},
		{Name: "c", Flags: TypeAngle, Bits: 16},
		{Name: "d", Flags: TypeTimeWindowBig, Bits: 20, Multiplier: 1000},
	})
	if err != nil {
		f.Fatal(err)
	}

	f.Fuzz(func(_ *testing.T, data []byte) {
		_ = d.Skip(bitio.NewReader(data))
		_ = d.Decode(bitio.NewReader(data), nil, &Values{}, 1)
		_, _ = NewRegistry().ReadDescription(bitio.NewReader(data), "x", 4)
	})
}
