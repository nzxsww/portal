package protocol

import (
	"testing"

	"github.com/paroxity/portal/protocol/proto924"
	goprotocol "github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

func TestBridgeTranslatesBothDirections(t *testing.T) {
	bridge := NewBridge(DefaultCatalog(), 924, 975)

	toBackend := bridge.ToBackend(&proto924.PlayerEnchantOptions{
		Options: []proto924.EnchantOption{
			{Cost: 10, Enchantments: goprotocol.ItemEnchantments{Slot: 0}, Name: "sharpness", RecipeNetworkID: 1},
		},
	}, nil)
	if len(toBackend) != 1 {
		t.Fatalf("expected 1 backend packet, got %d", len(toBackend))
	}
	if _, ok := toBackend[0].(*packet.PlayerEnchantOptions); !ok {
		t.Fatalf("expected upgraded PlayerEnchantOptions, got %T", toBackend[0])
	}

	toClient := bridge.ToClient(&packet.PlayerEnchantOptions{}, nil)
	if len(toClient) != 1 {
		t.Fatalf("expected 1 client packet, got %d", len(toClient))
	}
	if _, ok := toClient[0].(*proto924.PlayerEnchantOptions); !ok {
		t.Fatalf("expected downgraded PlayerEnchantOptions, got %T", toClient[0])
	}
}
