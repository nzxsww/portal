package convert

import (
	"testing"

	"github.com/sandertv/gophertunnel/minecraft"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

func TestDrop(t *testing.T) {
	pk := &packet.StartGame{}
	result := Drop(pk, nil)
	if result != nil {
		t.Fatal("expected nil from Drop")
	}
}

func TestIdentity(t *testing.T) {
	pk := &packet.StartGame{GameVersion: "1.26.2"}
	result := Identity(pk, nil)
	if len(result) != 1 {
		t.Fatalf("expected 1 packet, got %d", len(result))
	}
	if result[0].(*packet.StartGame).GameVersion != "1.26.2" {
		t.Fatal("expected packet unchanged")
	}
}

func TestHasAnyID(t *testing.T) {
	pk := &packet.StartGame{}
	if !HasAnyID(pk, packet.IDStartGame) {
		t.Fatal("expected HasAnyID to match StartGame")
	}
	if HasAnyID(pk, packet.IDMovePlayer) {
		t.Fatal("expected HasAnyID to not match MovePlayer")
	}
}

func TestDropIDs(t *testing.T) {
	pk := &packet.ItemRegistry{}
	result := DropIDs(pk, nil, packet.IDItemRegistry)
	if result != nil {
		t.Fatal("expected nil for dropped packet")
	}

	pk2 := &packet.StartGame{}
	result = DropIDs(pk2, nil, packet.IDItemRegistry)
	if len(result) != 1 {
		t.Fatalf("expected 1 packet, got %d", len(result))
	}
}

func TestCombine(t *testing.T) {
	c := Combine(packet.IDPlayerEnchantOptions,
		func(pk packet.Packet, conn *minecraft.Conn) []packet.Packet {
			return []packet.Packet{pk}
		},
		func(pk packet.Packet, conn *minecraft.Conn) []packet.Packet {
			return []packet.Packet{pk}
		},
	)
	if c.PacketID() != packet.IDPlayerEnchantOptions {
		t.Fatalf("expected ID %d, got %d", packet.IDPlayerEnchantOptions, c.PacketID())
	}
	result := c.ConvertToLatest(&packet.PlayerEnchantOptions{}, nil)
	if len(result) != 1 {
		t.Fatalf("expected 1 from ConvertToLatest, got %d", len(result))
	}
	result = c.ConvertFromLatest(&packet.PlayerEnchantOptions{}, nil)
	if len(result) != 1 {
		t.Fatalf("expected 1 from ConvertFromLatest, got %d", len(result))
	}
}

func TestChain(t *testing.T) {
	pk := &packet.StartGame{GameVersion: "1.26.20"}

	// A chain that drops nothing should pass through.
	result := Chain(pk, nil, Identity)
	if len(result) != 1 {
		t.Fatalf("expected 1 packet, got %d", len(result))
	}
	if result[0].(*packet.StartGame).GameVersion != "1.26.20" {
		t.Fatal("expected GameVersion unchanged")
	}

	// A chain with a drop step should return nil.
	result = Chain(pk, nil, Drop)
	if result != nil {
		t.Fatal("expected nil after Drop step")
	}

	// A chain with two steps where first is identity and second drops.
	result = Chain(pk, nil, Identity, Drop)
	if result != nil {
		t.Fatal("expected nil after Drop step (#2)")
	}

	// A chain with only a drop should return nil.
	result = Chain(pk, nil, Drop)
	if result != nil {
		t.Fatal("expected nil after Drop step (#3)")
	}
}

func TestWithID(t *testing.T) {
	c := WithID(packet.IDStartGame, Identity)
	if c.PacketID() != packet.IDStartGame {
		t.Fatalf("expected ID %d, got %d", packet.IDStartGame, c.PacketID())
	}
	result := c.ConvertToLatest(&packet.StartGame{}, nil)
	if len(result) != 1 {
		t.Fatalf("expected 1, got %d", len(result))
	}
	result = c.ConvertFromLatest(&packet.StartGame{}, nil)
	if len(result) != 1 {
		t.Fatalf("expected 1, got %d", len(result))
	}
}

func TestMultipleDropsInChain(t *testing.T) {
	// Test that chaining identity -> identity -> drop properly drops.
	pk := &packet.StartGame{}
	result := Chain(pk, nil, Identity, Identity, Drop)
	if result != nil {
		t.Fatal("expected nil after three steps ending with Drop")
	}

	// Test that chaining drop -> identity returns nil (drop short-circuits).
	result = Chain(pk, nil, Drop, Identity)
	if result != nil {
		t.Fatal("expected nil after Drop step even with subsequent Identity")
	}
}
