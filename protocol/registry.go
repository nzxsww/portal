// Package protocol provides a registry and chaining mechanism for multi-version
// protocol support in the Portal proxy, similar to ViaVersion in Java Edition.
package protocol

import (
	"fmt"
	"sort"

	"github.com/sandertv/gophertunnel/minecraft"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

// Adapter is implemented by protocol versions that know how to upgrade one step
// to the next supported version and downgrade one step from that newer version.
type Adapter interface {
	Upgrade(pk packet.Packet, conn *minecraft.Conn) []packet.Packet
	Downgrade(pk packet.Packet, conn *minecraft.Conn) []packet.Packet
}

// Descriptor is the full protocol descriptor used by the registry.
type Descriptor interface {
	minecraft.Protocol
	Adapter
}

// Chain manages a chain of protocol versions and provides automatic conversion
// traversal between them. Protocols are ordered by their ID (ascending = older first).
type Chain struct {
	// protos maps protocol ID to its descriptor.
	protos map[int32]Descriptor
	// ids is a sorted list of all protocol IDs (ascending).
	ids []int32
}

// NewChain creates a Chain from the given protocols. The protocols are sorted
// by their ID so that the chain is built correctly regardless of input order.
func NewChain(protos ...Descriptor) *Chain {
	c := &Chain{
		protos: make(map[int32]Descriptor),
	}
	for _, p := range protos {
		c.protos[p.ID()] = p
	}
	// Collect and sort IDs.
	for id := range c.protos {
		c.ids = append(c.ids, id)
	}
	sort.Slice(c.ids, func(i, j int) bool {
		return c.ids[i] < c.ids[j]
	})
	return c
}

// Lookup returns the protocol implementation for the given ID and a boolean
// indicating whether it was found.
func (c *Chain) Lookup(id int32) (minecraft.Protocol, bool) {
	entry, ok := c.protos[id]
	if !ok {
		return nil, false
	}
	return entry, true
}

// Next returns the protocol immediately newer than the one with the given ID,
// or nil if the given protocol is the latest registered.
func (c *Chain) Next(id int32) minecraft.Protocol {
	index := c.indexOf(id)
	if index == -1 || index+1 >= len(c.ids) {
		return nil
	}
	return c.protos[c.ids[index+1]]
}

// Resolve resolves either a protocol ID string or a version string.
func (c *Chain) Resolve(v string) (ID, bool) {
	if id, err := ParseID(v); err == nil {
		if _, ok := c.protos[id.Int32()]; ok {
			return id, true
		}
	}
	for _, proto := range c.protos {
		if proto.Ver() == v {
			return ID(proto.ID()), true
		}
	}
	return 0, false
}

// MustResolve resolves a version string or panics.
func (c *Chain) MustResolve(v string) ID {
	id, ok := c.Resolve(v)
	if !ok {
		panic(fmt.Sprintf("unknown protocol version %q", v))
	}
	return id
}

// Latest returns the protocol with the highest version number (the newest).
func (c *Chain) Latest() minecraft.Protocol {
	if len(c.ids) == 0 {
		return nil
	}
	return c.protos[c.ids[len(c.ids)-1]]
}

// Oldest returns the protocol with the lowest version number (the oldest).
func (c *Chain) Oldest() minecraft.Protocol {
	if len(c.ids) == 0 {
		return nil
	}
	return c.protos[c.ids[0]]
}

// All returns all registered protocols in ascending order (oldest first).
func (c *Chain) All() []minecraft.Protocol {
	result := make([]minecraft.Protocol, len(c.ids))
	for i, id := range c.ids {
		result[i] = c.protos[id]
	}
	return result
}

// IDs returns all registered protocol IDs in ascending order.
func (c *Chain) IDs() []int32 {
	out := make([]int32, len(c.ids))
	copy(out, c.ids)
	return out
}

// Len returns the number of registered protocols.
func (c *Chain) Len() int {
	return len(c.ids)
}

// ConvertBetween converts a packet between any two registered protocol IDs.
func (c *Chain) ConvertBetween(fromID, toID int32, pk packet.Packet, conn *minecraft.Conn) []packet.Packet {
	if fromID == toID {
		return []packet.Packet{pk}
	}
	if _, ok := c.protos[fromID]; !ok {
		return []packet.Packet{pk}
	}
	if _, ok := c.protos[toID]; !ok {
		return []packet.Packet{pk}
	}

	current := []packet.Packet{pk}
	switch {
	case fromID < toID:
		for _, id := range c.ids {
			if id < fromID || id >= toID {
				continue
			}
			current = applyStep(current, func(p packet.Packet) []packet.Packet {
				return c.protos[id].Upgrade(p, conn)
			})
			if current == nil {
				return nil
			}
		}
	case fromID > toID:
		for i := len(c.ids) - 2; i >= 0; i-- {
			id := c.ids[i]
			if id < toID || id >= fromID {
				continue
			}
			current = applyStep(current, func(p packet.Packet) []packet.Packet {
				return c.protos[id].Downgrade(p, conn)
			})
			if current == nil {
				return nil
			}
		}
	}
	return current
}

// ConvertFromLatestTo converts a packet (in the latest protocol format) down
// to the specified protocol version.
func (c *Chain) ConvertFromLatestTo(id int32, pk packet.Packet, conn *minecraft.Conn) []packet.Packet {
	latest := c.Latest()
	if latest == nil {
		return []packet.Packet{pk}
	}
	return c.ConvertBetween(latest.ID(), id, pk, conn)
}

// ConvertToLatestFrom converts a packet from the specified protocol version
// up to the latest format.
func (c *Chain) ConvertToLatestFrom(id int32, pk packet.Packet, conn *minecraft.Conn) []packet.Packet {
	latest := c.Latest()
	if latest == nil {
		return []packet.Packet{pk}
	}
	return c.ConvertBetween(id, latest.ID(), pk, conn)
}

// ConvertFromLatestToLatest is a no-op identity conversion for the latest protocol.
func (c *Chain) ConvertFromLatestToLatest(pk packet.Packet, conn *minecraft.Conn) []packet.Packet {
	return []packet.Packet{pk}
}

// ConvertToLatestFromLatest is a no-op identity conversion for the latest protocol.
func (c *Chain) ConvertToLatestFromLatest(pk packet.Packet, conn *minecraft.Conn) []packet.Packet {
	return []packet.Packet{pk}
}

func (c *Chain) indexOf(id int32) int {
	for i, candidate := range c.ids {
		if candidate == id {
			return i
		}
	}
	return -1
}

func applyStep(in []packet.Packet, step func(packet.Packet) []packet.Packet) []packet.Packet {
	if in == nil {
		return nil
	}
	out := make([]packet.Packet, 0, len(in))
	for _, current := range in {
		result := step(current)
		if result != nil {
			out = append(out, result...)
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}
