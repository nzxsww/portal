// Package convert provides utilities for building version-specific packet converters,
// reducing boilerplate in Protocol.ConvertToLatest and ConvertFromLatest implementations.
//
// Each protocol version that differs from the latest version typically needs to:
//  1. Drop packets that don't exist in that version
//  2. Convert structurally different packets to/from the latest format
//  3. Apply post-processing (e.g., override specific fields)
//
// The helpers in this package make these operations declarative.
package convert

import (
	"github.com/sandertv/gophertunnel/minecraft"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

// A PacketConverter converts a single packet type between two protocol versions.
// Implementations handle both directions: to-latest (client→server) and from-latest (server→client).
type PacketConverter interface {
	// PacketID is the packet ID this converter handles.
	PacketID() uint32

	// ConvertToLatest converts the packet from the old format to the latest format.
	ConvertToLatest(pk packet.Packet, conn *minecraft.Conn) []packet.Packet

	// ConvertFromLatest converts the packet from the latest format back to the old format.
	ConvertFromLatest(pk packet.Packet, conn *minecraft.Conn) []packet.Packet
}

// PacketConverterFunc is a functional implementation of PacketConverter for a single direction.
// Use Combine for bidirectional converters.
type PacketConverterFunc func(pk packet.Packet, conn *minecraft.Conn) []packet.Packet

// ConvertToLatest implements PacketConverter.
func (f PacketConverterFunc) ConvertToLatest(pk packet.Packet, conn *minecraft.Conn) []packet.Packet {
	return f(pk, conn)
}

// ConvertFromLatest implements PacketConverter.
func (f PacketConverterFunc) ConvertFromLatest(pk packet.Packet, conn *minecraft.Conn) []packet.Packet {
	return f(pk, conn)
}

// PacketID implements part of PacketConverter but panics — use WithID to attach an ID.
func (PacketConverterFunc) PacketID() uint32 { panic("PacketID not set; use WithID") }

// WithID creates a PacketConverter by attaching a PacketID to a function applied to both directions.
func WithID(id uint32, fn func(pk packet.Packet, conn *minecraft.Conn) []packet.Packet) PacketConverter {
	return &withID{id: id, fn: fn}
}

type withID struct {
	id uint32
	fn  func(pk packet.Packet, conn *minecraft.Conn) []packet.Packet
}

func (w *withID) PacketID() uint32                                          { return w.id }
func (w *withID) ConvertToLatest(pk packet.Packet, conn *minecraft.Conn) []packet.Packet   { return w.fn(pk, conn) }
func (w *withID) ConvertFromLatest(pk packet.Packet, conn *minecraft.Conn) []packet.Packet  { return w.fn(pk, conn) }

// Combine creates a bidirectional PacketConverter from separate to-latest and from-latest functions.
func Combine(id uint32, toLatest, fromLatest func(pk packet.Packet, conn *minecraft.Conn) []packet.Packet) PacketConverter {
	return &bidirectional{id: id, toLatest: toLatest, fromLatest: fromLatest}
}

type bidirectional struct {
	id         uint32
	toLatest   func(pk packet.Packet, conn *minecraft.Conn) []packet.Packet
	fromLatest func(pk packet.Packet, conn *minecraft.Conn) []packet.Packet
}

func (b *bidirectional) PacketID() uint32 { return b.id }
func (b *bidirectional) ConvertToLatest(pk packet.Packet, conn *minecraft.Conn) []packet.Packet {
	return b.toLatest(pk, conn)
}
func (b *bidirectional) ConvertFromLatest(pk packet.Packet, conn *minecraft.Conn) []packet.Packet {
	return b.fromLatest(pk, conn)
}

// Drop returns nil to signal that a packet should be silently dropped (not forwarded).
// Use this in ConvertFromLatest for packets that don't exist in older protocol versions.
func Drop(_ packet.Packet, _ *minecraft.Conn) []packet.Packet { return nil }

// Identity returns the packet unchanged.
// Use this as a pass-through when no conversion is needed for a specific packet type.
func Identity(pk packet.Packet, _ *minecraft.Conn) []packet.Packet {
	return []packet.Packet{pk}
}

// Chain applies a sequence of conversion steps to a packet. Each step receives the output
// of the previous step. This is useful when multiple modifications are needed.
func Chain(pk packet.Packet, conn *minecraft.Conn, steps ...func(pk packet.Packet, conn *minecraft.Conn) []packet.Packet) []packet.Packet {
	current := []packet.Packet{pk}
	for _, step := range steps {
		if current == nil {
			return nil
		}
		next := make([]packet.Packet, 0, len(current))
		for _, p := range current {
			result := step(p, conn)
			if result != nil {
				next = append(next, result...)
			}
		}
		if len(next) == 0 {
			return nil
		}
		current = next
	}
	return current
}

// HasAnyID returns true if pk's ID matches any of the given IDs.
func HasAnyID(pk packet.Packet, ids ...uint32) bool {
	id := pk.ID()
	for _, v := range ids {
		if id == v {
			return true
		}
	}
	return false
}

// DropIDs is a helper that drops packets whose IDs are in the given set.
// Use as a conversion step: if the packet ID matches, return nil (dropped).
func DropIDs(pk packet.Packet, _ *minecraft.Conn, ids ...uint32) []packet.Packet {
	if HasAnyID(pk, ids...) {
		return nil
	}
	return []packet.Packet{pk}
}
