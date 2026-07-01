package protocol

import (
	"testing"

	"github.com/paroxity/portal/protocol/proto924"
	"github.com/paroxity/portal/protocol/proto975"
	goprotocol "github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

// TestChainCreation verifies that a chain is correctly ordered and linked.
func TestChainCreation(t *testing.T) {
	p975 := proto975.Protocol{}
	p924 := proto924.Protocol{}

	c := NewChain(p924, p975)
	if c.Len() != 2 {
		t.Fatalf("expected 2 protocols in chain, got %d", c.Len())
	}

	// Must be in ascending order: 924 first, 975 second.
	ids := c.IDs()
	if ids[0] != 924 || ids[1] != 975 {
		t.Fatalf("expected IDs [924, 975], got %v", ids)
	}

	// Lookup existing
	if _, ok := c.Lookup(924); !ok {
		t.Fatal("expected to find protocol 924")
	}
	if _, ok := c.Lookup(975); !ok {
		t.Fatal("expected to find protocol 975")
	}
	// Lookup non-existing
	if _, ok := c.Lookup(0); ok {
		t.Fatal("unexpectedly found protocol 0")
	}

	// Latest/Oldest
	if c.Latest().ID() != 975 {
		t.Fatalf("expected latest ID 975, got %d", c.Latest().ID())
	}
	if c.Oldest().ID() != 924 {
		t.Fatalf("expected oldest ID 924, got %d", c.Oldest().ID())
	}

	// Next
	if c.Next(924).ID() != 975 {
		t.Fatalf("expected Next(924) == 975, got %d", c.Next(924).ID())
	}
	if c.Next(975) != nil {
		t.Fatal("expected Next(975) == nil")
	}
}

// TestChainAll verifies that All() returns protocols in ascending order.
func TestChainAll(t *testing.T) {
	p975 := proto975.Protocol{}
	p924 := proto924.Protocol{}

	c := NewChain(p924, p975)
	all := c.All()
	if len(all) != 2 {
		t.Fatalf("expected 2 protocols, got %d", len(all))
	}
	if all[0].ID() != 924 {
		t.Fatalf("expected first protocol ID 924, got %d", all[0].ID())
	}
	if all[1].ID() != 975 {
		t.Fatalf("expected second protocol ID 975, got %d", all[1].ID())
	}
}

// TestChainRegistrationOrder verifies that the chain works regardless of input order.
func TestChainRegistrationOrder(t *testing.T) {
	p975 := proto975.Protocol{}
	p924 := proto924.Protocol{}

	c := NewChain(p975, p924) // reversed input
	ids := c.IDs()
	if ids[0] != 924 || ids[1] != 975 {
		t.Fatalf("expected IDs [924, 975] after sorting, got %v", ids)
	}

	if c.Next(924).ID() != 975 {
		t.Fatalf("expected Next(924) == 975 after reorder, got %d", c.Next(924).ID())
	}
	if c.Next(975) != nil {
		t.Fatal("expected Next(975) == nil")
	}
}

// TestSingleProtocolChain verifies that a chain with a single protocol works.
func TestSingleProtocolChain(t *testing.T) {
	p975 := proto975.Protocol{}
	c := NewChain(p975)

	if c.Len() != 1 {
		t.Fatalf("expected 1 protocol, got %d", c.Len())
	}
	if c.Latest().ID() != 975 {
		t.Fatalf("expected latest ID 975, got %d", c.Latest().ID())
	}
	if c.Oldest().ID() != 975 {
		t.Fatalf("expected oldest ID 975, got %d", c.Oldest().ID())
	}
	if c.Next(975) != nil {
		t.Fatal("expected Next(975) == nil")
	}
}

// TestEmptyChain verifies that an empty chain returns nil for all queries.
func TestEmptyChain(t *testing.T) {
	c := NewChain()
	if c.Len() != 0 {
		t.Fatalf("expected empty chain, got len %d", c.Len())
	}
	if c.Latest() != nil {
		t.Fatal("expected latest == nil")
	}
	if c.Oldest() != nil {
		t.Fatal("expected oldest == nil")
	}
	if c.Next(0) != nil {
		t.Fatal("expected Next == nil")
	}
	if _, ok := c.Lookup(924); ok {
		t.Fatal("unexpectedly found protocol")
	}
}

// TestConvertFromLatestTo verifies conversion targeting a specific protocol.
func TestConvertFromLatestTo(t *testing.T) {
	p975 := proto975.Protocol{}
	p924 := proto924.Protocol{}
	c := NewChain(p924, p975)

	// Converting the latest protocol to the latest should be a no-op.
	startGame := &packet.StartGame{GameVersion: "1.26.20"}
	result := c.ConvertFromLatestTo(975, startGame, nil)
	if len(result) != 1 {
		t.Fatalf("expected 1 packet, got %d", len(result))
	}
	_, ok := result[0].(*packet.StartGame)
	if !ok {
		t.Fatal("expected *packet.StartGame")
	}

	// Converting to an unknown protocol should return the packet unchanged.
	unknown := &packet.StartGame{GameVersion: "1.26.20"}
	result = c.ConvertFromLatestTo(0, unknown, nil)
	if len(result) != 1 {
		t.Fatalf("expected 1 packet for unknown proto, got %d", len(result))
	}
	_ = result[0].(*packet.StartGame)
}

// TestConvertToLatestFrom verifies conversion from a specific protocol to latest.
func TestConvertToLatestFrom(t *testing.T) {
	p975 := proto975.Protocol{}
	p924 := proto924.Protocol{}

	// Test with proper chain setup (Next references set).
	c := NewChain(p924, p975)

	// Converting from latest should be a no-op.
	pk := &packet.StartGame{GameVersion: "1.26.20"}
	result := c.ConvertToLatestFrom(975, pk, nil)
	if len(result) != 1 {
		t.Fatalf("expected 1 packet, got %d", len(result))
	}
	sg := result[0].(*packet.StartGame)
	if sg.GameVersion != "1.26.20" {
		t.Fatalf("expected GameVersion 1.26.20, got %s", sg.GameVersion)
	}

	// Converting from an unknown protocol should return the packet unchanged.
	unknown := &packet.StartGame{GameVersion: "1.26.2"}
	result = c.ConvertToLatestFrom(0, unknown, nil)
	if len(result) != 1 {
		t.Fatalf("expected 1 packet for unknown proto, got %d", len(result))
	}
	if result[0].(*packet.StartGame).GameVersion != "1.26.2" {
		t.Fatal("expected unchanged GameVersion")
	}
}

// TestChainIDs verifies the IDs method returns a copy.
func TestChainIDs(t *testing.T) {
	p975 := proto975.Protocol{}
	p924 := proto924.Protocol{}
	c := NewChain(p924, p975)

	ids := c.IDs()
	if len(ids) != 2 {
		t.Fatalf("expected 2 IDs, got %d", len(ids))
	}

	// Verify it returns a copy by modifying.
	ids[0] = 9999
	if c.IDs()[0] == 9999 {
		t.Fatal("IDs() did not return a copy")
	}
}

// TestPlayerEnchantOptionsRoundTrip verifies ConvertToLatest + ConvertFromLatest are inverses.
func TestPlayerEnchantOptionsRoundTrip(t *testing.T) {
	p924 := proto924.Protocol{}

	// Start with a 924 PlayerEnchantOptions.
	orig := &proto924.PlayerEnchantOptions{
		Options: []proto924.EnchantOption{
			{Cost: 30, Enchantments: goprotocol.ItemEnchantments{Slot: 0}, Name: "sharpness", RecipeNetworkID: 1},
			{Cost: 45, Enchantments: goprotocol.ItemEnchantments{Slot: 1}, Name: "protection", RecipeNetworkID: 2},
		},
	}

	// ConvertToLatest should convert to standard packet.PlayerEnchantOptions.
	converted := p924.ConvertToLatest(orig, nil)
	if len(converted) != 1 {
		t.Fatalf("expected 1 packet after ConvertToLatest, got %d", len(converted))
	}
	stdPk, ok := converted[0].(*packet.PlayerEnchantOptions)
	if !ok {
		t.Fatalf("expected *packet.PlayerEnchantOptions, got %T", converted[0])
	}
	if len(stdPk.Options) != 2 {
		t.Fatalf("expected 2 options, got %d", len(stdPk.Options))
	}
	if stdPk.Options[0].Cost != 30 {
		t.Fatalf("expected Cost 30, got %d", stdPk.Options[0].Cost)
	}
	if stdPk.Options[1].Cost != 45 {
		t.Fatalf("expected Cost 45, got %d", stdPk.Options[1].Cost)
	}

	// ConvertFromLatest should give back the 924 format.
	back := p924.ConvertFromLatest(stdPk, nil)
	if len(back) != 1 {
		t.Fatalf("expected 1 packet after ConvertFromLatest, got %d", len(back))
	}
	back924, ok := back[0].(*proto924.PlayerEnchantOptions)
	if !ok {
		t.Fatalf("expected *proto924.PlayerEnchantOptions, got %T", back[0])
	}
	if len(back924.Options) != 2 {
		t.Fatalf("expected 2 options after round trip, got %d", len(back924.Options))
	}
	if back924.Options[0].Cost != 30 {
		t.Fatalf("expected Cost 30 after round trip, got %d", back924.Options[0].Cost)
	}
	if back924.Options[1].Cost != 45 {
		t.Fatalf("expected Cost 45 after round trip, got %d", back924.Options[1].Cost)
	}
}

// TestConvertPacksNewerDropped verifies that packets not in 924 are dropped by ConvertFromLatest.
func TestConvertPacksNewerDropped(t *testing.T) {
	p924 := proto924.Protocol{}

	// JigsawStructureData is added to the 975 login sequence but not sent to 924 clients.
	jigsaw := &packet.JigsawStructureData{}
	result := p924.ConvertFromLatest(jigsaw, nil)
	if result != nil {
		t.Fatal("expected nil (dropped) for JigsawStructureData packet")
	}

	// StartGame should downgrade to the 924 wrapper.
	sg := &packet.StartGame{GameVersion: "1.26.20"}
	result = p924.ConvertFromLatest(sg, nil)
	if len(result) != 1 {
		t.Fatalf("expected 1 StartGame, got %d", len(result))
	}
	if _, ok := result[0].(*proto924.StartGame); !ok {
		t.Fatalf("expected *proto924.StartGame, got %T", result[0])
	}

	// ItemRegistry is part of the 924 login sequence and must pass through.
	itemReg := &packet.ItemRegistry{}
	result = p924.ConvertFromLatest(itemReg, nil)
	if len(result) != 1 {
		t.Fatalf("expected 1 ItemRegistry, got %d", len(result))
	}
	if _, ok := result[0].(*packet.ItemRegistry); !ok {
		t.Fatalf("expected *packet.ItemRegistry, got %T", result[0])
	}
}
