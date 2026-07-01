package protocol

import (
	"testing"

	"github.com/paroxity/portal/protocol/proto924"
	"github.com/sandertv/gophertunnel/minecraft"
	goprotocol "github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

func TestBuildLoginBootstrapPackets(t *testing.T) {
	data := minecraft.GameData{
		EntityRuntimeID:              12,
		WorldName:                    "lobby",
		ChunkRadius:                  8,
		Items:                        []goprotocol.ItemEntry{{Name: "minecraft:stone", RuntimeID: 1}},
		PlayerPermissions:            1,
		ServerAuthoritativeInventory: true,
	}
	packets := BuildLoginBootstrapPackets(data)

	if len(packets) != 4 {
		t.Fatalf("expected 4 bootstrap packets without dimensions, got %d", len(packets))
	}
	if _, ok := packets[0].(*packet.JigsawStructureData); !ok {
		t.Fatalf("expected JigsawStructureData first, got %T", packets[0])
	}
	if _, ok := packets[1].(*packet.VoxelShapes); !ok {
		t.Fatalf("expected VoxelShapes second, got %T", packets[1])
	}
	if sg, ok := packets[2].(*packet.StartGame); !ok || sg.EntityRuntimeID != 12 {
		t.Fatalf("expected StartGame with runtime 12, got %T", packets[2])
	} else if sg.ServerChunkTickRadius != 8 {
		t.Fatalf("expected StartGame ServerChunkTickRadius 8, got %d", sg.ServerChunkTickRadius)
	}
	if reg, ok := packets[3].(*packet.ItemRegistry); !ok || len(reg.Items) != 1 {
		t.Fatalf("expected ItemRegistry with items, got %T", packets[3])
	}
}

func TestTranslateLoginBootstrap924From975(t *testing.T) {
	bridge := NewBridge(DefaultCatalog(), 924, 975)
	data := minecraft.GameData{
		EntityRuntimeID: 12,
		Items:           []goprotocol.ItemEntry{{Name: "minecraft:stone", RuntimeID: 1}},
	}

	got := TranslateLoginBootstrap(bridge, nil, BuildLoginBootstrapPackets(data))
	if len(got) != 2 {
		t.Fatalf("expected StartGame + ItemRegistry for 924 client, got %d packets", len(got))
	}
	if _, ok := got[0].(*proto924.StartGame); !ok {
		t.Fatalf("expected *proto924.StartGame, got %T", got[0])
	}
	if _, ok := got[1].(*packet.ItemRegistry); !ok {
		t.Fatalf("expected *packet.ItemRegistry, got %T", got[1])
	}
}

func TestValidateLoginBootstrapPackets(t *testing.T) {
	bridge := NewBridge(DefaultCatalog(), 924, 975)
	data := minecraft.GameData{
		EntityRuntimeID: 12,
		Items:           []goprotocol.ItemEntry{{Name: "minecraft:stone", RuntimeID: 1}},
	}

	for _, pk := range BuildLoginBootstrapPackets(data) {
		if err := validateLoginBootstrapPacket(bridge, nil, pk); err != nil {
			t.Fatalf("unexpected validation error for %T: %v", pk, err)
		}
	}
}
