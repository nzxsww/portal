package protocol

import (
	"testing"

	"github.com/paroxity/portal/protocol/proto924"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

func TestBridgeRecalculatesForTransfer(t *testing.T) {
	chain := DefaultCatalog()

	// Client 924 on backend 975.
	initial := NewBridge(chain, 924, 975)
	sg := &packet.StartGame{GameVersion: "1.26.20"}
	got := initial.ToClient(sg, nil)
	if _, ok := got[0].(*proto924.StartGame); !ok {
		t.Fatalf("expected downgraded StartGame on 924 client, got %T", got[0])
	}

	// Transfer to another 975 backend keeps the same client-side downgrade path.
	sameBackend := NewBridge(chain, 924, 975)
	got = sameBackend.ToClient(sg, nil)
	if _, ok := got[0].(*proto924.StartGame); !ok {
		t.Fatalf("expected downgraded StartGame after transfer to 975, got %T", got[0])
	}

	// Transfer to a 924 backend becomes identity on the client path.
	to924Backend := NewBridge(chain, 924, 924)
	got = to924Backend.ToClient(sg, nil)
	if _, ok := got[0].(*packet.StartGame); !ok {
		t.Fatalf("expected identity StartGame for matching versions, got %T", got[0])
	}

	// Reverse direction: 975 client on 924 backend downgrades client packets for the backend wire.
	reverse := NewBridge(chain, 975, 924)
	toBackend := reverse.ToBackend(&packet.StartGame{GameVersion: "1.26.20"}, nil)
	if len(toBackend) != 1 {
		t.Fatalf("expected 1 backend packet, got %d", len(toBackend))
	}
	if _, ok := toBackend[0].(*proto924.StartGame); !ok {
		t.Fatalf("expected *proto924.StartGame on 924 backend path, got %T", toBackend[0])
	}
}

func TestBridgeDropsPostLoginNewerPacketsFor924Client(t *testing.T) {
	bridge := NewBridge(DefaultCatalog(), 924, 975)

	for _, pk := range []packet.Packet{
		&packet.JigsawStructureData{},
		&packet.VoxelShapes{},
	} {
		if got := bridge.ToClient(pk, nil); got != nil {
			t.Fatalf("%T should be dropped for 924 client, got %d packets", pk, len(got))
		}
	}

	itemReg := &packet.ItemRegistry{}
	if got := bridge.ToClient(itemReg, nil); len(got) != 1 {
		t.Fatalf("ItemRegistry should pass through for 924 client, got %d packets", len(got))
	}
}
