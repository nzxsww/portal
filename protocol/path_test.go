package protocol

import (
	"testing"

	"github.com/paroxity/portal/protocol/proto924"
	goprotocol "github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

func TestPathApplyUpgradeAndDowngrade(t *testing.T) {
	chain := DefaultCatalog()

	upgraded := NewPath(chain, 924, 975).Apply(&proto924.PlayerEnchantOptions{
		Options: []proto924.EnchantOption{
			{Cost: 10, Enchantments: goprotocol.ItemEnchantments{Slot: 0}, Name: "sharpness", RecipeNetworkID: 1},
		},
	}, nil)
	if len(upgraded) != 1 {
		t.Fatalf("expected 1 upgraded packet, got %d", len(upgraded))
	}
	if _, ok := upgraded[0].(*packet.PlayerEnchantOptions); !ok {
		t.Fatalf("expected *packet.PlayerEnchantOptions after upgrade, got %T", upgraded[0])
	}

	downgraded := NewPath(chain, 975, 924).Apply(&packet.PlayerEnchantOptions{}, nil)
	if len(downgraded) != 1 {
		t.Fatalf("expected 1 downgraded packet, got %d", len(downgraded))
	}
	if _, ok := downgraded[0].(*proto924.PlayerEnchantOptions); !ok {
		t.Fatalf("expected *proto924.PlayerEnchantOptions after downgrade, got %T", downgraded[0])
	}
}
