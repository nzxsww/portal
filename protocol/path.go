package protocol

import (
	"github.com/sandertv/gophertunnel/minecraft"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

// Path represents a concrete translation path between two protocol versions.
type Path struct {
	chain *Chain
	from  ID
	to    ID
}

// NewPath creates a translation path between two protocol IDs.
func NewPath(chain *Chain, from, to ID) Path {
	return Path{chain: chain, from: from, to: to}
}

// From returns the source protocol ID.
func (p Path) From() ID {
	return p.from
}

// To returns the destination protocol ID.
func (p Path) To() ID {
	return p.to
}

// Apply translates a packet from the source protocol to the destination one.
func (p Path) Apply(pk packet.Packet, conn *minecraft.Conn) []packet.Packet {
	if p.chain == nil {
		return []packet.Packet{pk}
	}
	return p.chain.ConvertBetween(p.from.Int32(), p.to.Int32(), pk, conn)
}
