package proto924

import (
	goprotocol "github.com/sandertv/gophertunnel/minecraft/protocol"
)

// writer implements the goprotocol.IO interface for writing protocol 924 wire format.
// Protocol 924 uses Varuint32 for the Y component of BlockPos (protocol 975 uses Varint32).
// It also delegates ItemInstanceNew to ItemInstance for 924 compatibility.
type writer struct {
	*goprotocol.Writer
}

// newWriter creates a new writer wrapping the given protocol.Writer.
func newWriter(w *goprotocol.Writer) *writer {
	return &writer{Writer: w}
}

// BlockPos writes a block position with Varint32 X, Varuint32 Y, Varint32 Z.
func (w *writer) BlockPos(x *goprotocol.BlockPos) {
	w.Varint32(&x[0])
	y := uint32(x[1])
	w.Varuint32(&y)
	w.Varint32(&x[2])
}

// ItemInstanceNew delegates to ItemInstance for protocol 924 compatibility.
func (w *writer) ItemInstanceNew(i *goprotocol.ItemInstance) {
	w.ItemInstance(i)
}

// Float64 writes a float64 value for interface compliance.
func (w *writer) Float64(x *float64) {
	w.Writer.Float64(x)
}

// compile-time interface check
var _ goprotocol.IO = (*writer)(nil)
