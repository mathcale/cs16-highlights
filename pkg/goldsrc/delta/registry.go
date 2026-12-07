package delta

import (
	"fmt"

	"github.com/mathcale/cs16-highlights/pkg/goldsrc/bitio"
)

// MetaName is the name of the built-in description of a delta description field.
const MetaName = "delta_description_t"

// Indexes of the fields of Meta.
const (
	metaFlags = iota
	metaName
	metaOffset
	metaSize
	metaBits
	metaMultiplier
	metaPostMultiplier
)

// Meta is the built-in description that svc_deltadescription fields are encoded with.
var Meta = mustMeta()

func mustMeta() *Description {
	d, err := NewDescription(MetaName, []Field{
		{Name: "flags", Flags: TypeInteger, Bits: 32},
		{Name: "name", Flags: TypeString, Bits: 8},
		{Name: "offset", Flags: TypeInteger, Bits: 16},
		{Name: "size", Flags: TypeInteger, Bits: 8},
		{Name: "bits", Flags: TypeInteger, Bits: 8},
		{Name: "premultiplier", Flags: TypeFloat, Bits: 32, Multiplier: 4000},
		{Name: "postmultiplier", Flags: TypeFloat, Bits: 32, Multiplier: 4000},
	})
	if err != nil {
		panic(err)
	}

	return d
}

// Registry holds the named descriptions a server has sent.
type Registry struct {
	descs map[string]*Description
}

// NewRegistry returns a registry that only knows Meta.
func NewRegistry() *Registry {
	return &Registry{descs: map[string]*Description{MetaName: Meta}}
}

// Lookup returns the named description, or nil.
func (g *Registry) Lookup(name string) *Description { return g.descs[name] }

// Len reports how many descriptions are registered, Meta included.
func (g *Registry) Len() int { return len(g.descs) }

// Define registers a description, replacing any earlier one of the same name.
func (g *Registry) Define(name string, fields []Field) (*Description, error) {
	d, err := NewDescription(name, fields)
	if err != nil {
		return nil, err
	}

	g.descs[name] = d

	return d, nil
}

// ReadDescription reads the count fields of a svc_deltadescription (from the first bit of the
// bit-packed section) and registers them under name, replacing any earlier description.
func (g *Registry) ReadDescription(r *bitio.Reader, name string, count int) (*Description, error) {
	if count < 0 || count > MaxFields {
		return nil, fmt.Errorf("%w: %s has %d", ErrTooManyFields, name, count)
	}

	fields := make([]Field, count)

	var v Values
	for i := range fields {
		if err := Meta.Decode(r, nil, &v, 0); err != nil {
			return nil, fmt.Errorf("delta: %s field %d: %w", name, i, err)
		}

		fields[i] = Field{
			Name:           v.Str[metaName],
			Flags:          uint32(v.Num[metaFlags]),
			Offset:         uint32(v.Num[metaOffset]),
			Size:           uint32(v.Num[metaSize]),
			Bits:           uint32(v.Num[metaBits]),
			Multiplier:     float32(v.Num[metaMultiplier]),
			PostMultiplier: float32(v.Num[metaPostMultiplier]),
		}
	}

	return g.Define(name, fields)
}
