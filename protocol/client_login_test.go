package protocol

import (
	"testing"

	"github.com/paroxity/portal/protocol/proto924"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

// TestLoginBootstrapPackets verifies the packets emitted during StartGameTimeout are
// converted or dropped correctly for a 924 client connected to a 975 backend.
func TestLoginBootstrapPackets(t *testing.T) {
	chain := DefaultCatalog()
	bridge := NewBridge(chain, 924, 975)
	p924 := proto924.Protocol{}

	loginPackets := []packet.Packet{
		&packet.JigsawStructureData{},
		&packet.VoxelShapes{},
		&packet.StartGame{GameVersion: "1.26.20", EntityRuntimeID: 1},
		&packet.ItemRegistry{},
	}

	for _, pk := range loginPackets {
		got := bridge.ToClient(pk, nil)
		switch pk.(type) {
		case *packet.StartGame:
			if len(got) != 1 {
				t.Fatalf("StartGame: expected 1 packet, got %d", len(got))
			}
			if _, ok := got[0].(*proto924.StartGame); !ok {
				t.Fatalf("StartGame: expected *proto924.StartGame, got %T", got[0])
			}
		case *packet.ItemRegistry:
			if len(got) != 1 {
				t.Fatalf("ItemRegistry: expected 1 packet, got %d", len(got))
			}
			if _, ok := got[0].(*packet.ItemRegistry); !ok {
				t.Fatalf("ItemRegistry: expected *packet.ItemRegistry, got %T", got[0])
			}
		default:
			if got != nil {
				t.Fatalf("%T: expected drop during login bootstrap, got %d packets", pk, len(got))
			}
		}
	}

	// Direct proto924 conversion should match bridge output for StartGame.
	sg := &packet.StartGame{GameVersion: "1.26.20", EntityRuntimeID: 42}
	direct := p924.ConvertFromLatest(sg, nil)
	viaBridge := bridge.ToClient(sg, nil)
	if len(direct) != len(viaBridge) {
		t.Fatalf("bridge/direct length mismatch: %d vs %d", len(direct), len(viaBridge))
	}
	if _, ok := direct[0].(*proto924.StartGame); !ok {
		t.Fatalf("expected *proto924.StartGame from direct conversion, got %T", direct[0])
	}
}
