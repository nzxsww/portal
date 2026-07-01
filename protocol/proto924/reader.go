package proto924

import (
	goprotocol "github.com/sandertv/gophertunnel/minecraft/protocol"
)

// reader implements the goprotocol.IO interface for reading protocol 924 (Minecraft 1.26.2) wire format.
// Protocol 924 uses Varuint32 for the Y component of BlockPos (protocol 975 uses Varint32).
// It also delegates ItemInstanceNew to ItemInstance for 924 compatibility.
type reader struct {
	*goprotocol.Reader
}

// newReader creates a new reader wrapping the given protocol.Reader.
func newReader(r *goprotocol.Reader) *reader {
	return &reader{Reader: r}
}

// BlockPos reads a block position with Varint32 X, Varuint32 Y, Varint32 Z.
func (r *reader) BlockPos(x *goprotocol.BlockPos) {
	r.Varint32(&x[0])
	var y uint32
	r.Varuint32(&y)
	x[1] = int32(y)
	r.Varint32(&x[2])
}

// ItemInstanceNew delegates to ItemInstance for protocol 924 compatibility.
func (r *reader) ItemInstanceNew(i *goprotocol.ItemInstance) {
	r.ItemInstance(i)
}

// Float64 reads a float64 value for interface compliance.
func (r *reader) Float64(x *float64) {
	r.Reader.Float64(x)
}

// compile-time interface check
var _ goprotocol.IO = (*reader)(nil)
