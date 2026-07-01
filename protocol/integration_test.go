package protocol

import (
	"testing"

	"github.com/paroxity/portal/protocol/proto924"
	"github.com/sandertv/gophertunnel/minecraft"
	goprotocol "github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

func TestIntegration(t *testing.T) {
	t.Run("BootstrapFlow", testBootstrapFlowIntegration)
	t.Run("AllExcludedPacketsDropped", testAllExcludedPacketsDropped)
	t.Run("ReplacedPacketsRoundTrip", testReplacedPacketsRoundTrip)
	t.Run("SpawnPacketsConversion", testSpawnPacketsConversion)
	t.Run("PrepareGameDataIntegration", testPrepareGameDataIntegration)
}

func testBootstrapFlowIntegration(t *testing.T) {
	bridge := NewBridge(DefaultCatalog(), 924, 975)
	data := minecraft.GameData{
		EntityRuntimeID: 42,
		WorldName:       "integration",
		Items: []goprotocol.ItemEntry{
			{Name: "minecraft:stone", RuntimeID: 1},
		},
	}

	packets := BuildLoginBootstrapPackets(data)
	if len(packets) != 4 {
		t.Fatalf("expected 4 bootstrap packets, got %d", len(packets))
	}

	got := TranslateLoginBootstrap(bridge, nil, packets)
	if len(got) != 2 {
		t.Fatalf("expected 2 packets after translation (StartGame + ItemRegistry), got %d", len(got))
	}
	if _, ok := got[0].(*proto924.StartGame); !ok {
		t.Fatalf("expected *proto924.StartGame, got %T", got[0])
	}
	if _, ok := got[1].(*packet.ItemRegistry); !ok {
		t.Fatalf("expected *packet.ItemRegistry, got %T", got[1])
	}
}

func testAllExcludedPacketsDropped(t *testing.T) {
	bridge := NewBridge(DefaultCatalog(), 924, 975)
	pool := packet.NewServerPool()

	direct := map[uint32]packet.Packet{
		packet.IDServerBoundDataStore:              &packet.ServerBoundDataStore{},
		packet.IDResourcePacksReadyForValidation:   &packet.ResourcePacksReadyForValidation{},
		packet.IDPartyChanged:                      &packet.PartyChanged{},
		packet.IDServerBoundDataDrivenScreenClosed: &packet.ServerBoundDataDrivenScreenClosed{},
	}

	for _, id := range proto924.ExcludedPackets {
		var pk packet.Packet
		if p, ok := direct[id]; ok {
			pk = p
		} else {
			factory, ok := pool[id]
			if !ok {
				t.Fatalf("excluded packet ID %d not found in server pool or direct map", id)
			}
			pk = factory()
		}
		result := bridge.ToClient(pk, nil)
		if result != nil {
			t.Fatalf("expected excluded packet %T (ID=%d) to be dropped, got %d packets", pk, id, len(result))
		}
	}
}

func testReplacedPacketsRoundTrip(t *testing.T) {
	bridge := NewBridge(DefaultCatalog(), 924, 975)

	orig924 := &proto924.PlayerEnchantOptions{
		Options: []proto924.EnchantOption{
			{Cost: 30, Enchantments: goprotocol.ItemEnchantments{Slot: 0}, Name: "sharpness", RecipeNetworkID: 1},
		},
	}

	upgraded := bridge.ToBackend(orig924, nil)
	if len(upgraded) != 1 {
		t.Fatalf("expected 1 upgraded packet, got %d", len(upgraded))
	}
	upgradedPk, ok := upgraded[0].(*packet.PlayerEnchantOptions)
	if !ok {
		t.Fatalf("expected *packet.PlayerEnchantOptions after upgrade, got %T", upgraded[0])
	}
	if len(upgradedPk.Options) != 1 {
		t.Fatalf("expected 1 option after upgrade, got %d", len(upgradedPk.Options))
	}
	if upgradedPk.Options[0].Cost != 30 {
		t.Fatalf("expected Cost 30 after upgrade, got %d", upgradedPk.Options[0].Cost)
	}

	downgraded := bridge.ToClient(upgraded[0], nil)
	if len(downgraded) != 1 {
		t.Fatalf("expected 1 downgraded packet, got %d", len(downgraded))
	}
	back924, ok := downgraded[0].(*proto924.PlayerEnchantOptions)
	if !ok {
		t.Fatalf("expected *proto924.PlayerEnchantOptions after downgrade, got %T", downgraded[0])
	}
	if len(back924.Options) != 1 {
		t.Fatalf("expected 1 option after round trip, got %d", len(back924.Options))
	}
	if back924.Options[0].Cost != 30 {
		t.Fatalf("expected Cost 30 after round trip, got %d", back924.Options[0].Cost)
	}
}

func testSpawnPacketsConversion(t *testing.T) {
	bridge := NewBridge(DefaultCatalog(), 924, 975)

	tests := []struct {
		name    string
		backend packet.Packet
		check   func(t *testing.T, pk packet.Packet)
	}{
		{
			name: "PlaySound",
			backend: &packet.PlaySound{
				SoundName: "random.break",
				Pitch:     1.0,
				Volume:    0.5,
			},
			check: func(t *testing.T, pk packet.Packet) {
				converted, ok := pk.(*proto924.PlaySound)
				if !ok {
					t.Fatalf("expected *proto924.PlaySound, got %T", pk)
				}
				if converted.SoundName != "random.break" {
					t.Fatalf("expected SoundName 'random.break', got %q", converted.SoundName)
				}
			},
		},
		{
			name: "ActorEvent",
			backend: &packet.ActorEvent{
				EntityRuntimeID: 1,
				EventType:       2,
				EventData:       3,
			},
			check: func(t *testing.T, pk packet.Packet) {
				converted, ok := pk.(*proto924.ActorEvent)
				if !ok {
					t.Fatalf("expected *proto924.ActorEvent, got %T", pk)
				}
				if converted.EntityRuntimeID != 1 {
					t.Fatalf("expected EntityRuntimeID 1, got %d", converted.EntityRuntimeID)
				}
				if converted.EventType != 2 {
					t.Fatalf("expected EventType 2, got %d", converted.EventType)
				}
				if converted.EventData != 3 {
					t.Fatalf("expected EventData 3, got %d", converted.EventData)
				}
			},
		},
		{
			name: "LevelSoundEvent",
			backend: &packet.LevelSoundEvent{
				SoundType:  1,
				ExtraData:  2,
				EntityType: "minecraft:zombie",
			},
			check: func(t *testing.T, pk packet.Packet) {
				converted, ok := pk.(*proto924.LevelSoundEvent)
				if !ok {
					t.Fatalf("expected *proto924.LevelSoundEvent, got %T", pk)
				}
				if converted.SoundType != 1 {
					t.Fatalf("expected SoundType 1, got %d", converted.SoundType)
				}
				if converted.EntityType != "minecraft:zombie" {
					t.Fatalf("expected EntityType 'minecraft:zombie', got %q", converted.EntityType)
				}
			},
		},
		{
			name: "UpdateClientInputLocks",
			backend: &packet.UpdateClientInputLocks{
				Locks: 7,
			},
			check: func(t *testing.T, pk packet.Packet) {
				converted, ok := pk.(*proto924.UpdateClientInputLocks)
				if !ok {
					t.Fatalf("expected *proto924.UpdateClientInputLocks, got %T", pk)
				}
				if converted.Locks != 7 {
					t.Fatalf("expected Locks 7, got %d", converted.Locks)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := bridge.ToClient(tt.backend, nil)
			if len(result) != 1 {
				t.Fatalf("expected 1 packet, got %d", len(result))
			}
			tt.check(t, result[0])
		})
	}
}

func testPrepareGameDataIntegration(t *testing.T) {
	bridge := NewBridge(DefaultCatalog(), 924, 975)
	input := minecraft.GameData{
		EntityRuntimeID:         100,
		BaseGameVersion:         "1.26.20",
		UseBlockNetworkIDHashes: true,
		ChunkRadius:             16,
		PlayerPermissions:       2,
		WorldName:               "test_world",
		Items: []goprotocol.ItemEntry{
			{Name: "minecraft:stone", RuntimeID: 1},
		},
	}

	data := PrepareGameData(924, 975, input)

	if data.BaseGameVersion != "" {
		t.Fatalf("expected BaseGameVersion cleared for 924, got %q", data.BaseGameVersion)
	}
	if data.UseBlockNetworkIDHashes != input.UseBlockNetworkIDHashes {
		t.Fatalf("expected UseBlockNetworkIDHashes %v for 924, got %v", input.UseBlockNetworkIDHashes, data.UseBlockNetworkIDHashes)
	}
	if data.ChunkRadius != 8 {
		t.Fatalf("expected ChunkRadius 8 for 924, got %d", data.ChunkRadius)
	}

	boot := BuildLoginBootstrapPackets(data)
	got := TranslateLoginBootstrap(bridge, nil, boot)
	if len(got) != 2 {
		t.Fatalf("expected 2 packets after PrepareGameData + bootstrap + translate, got %d", len(got))
	}
	if sg, ok := got[0].(*proto924.StartGame); !ok {
		t.Fatalf("expected *proto924.StartGame, got %T", got[0])
	} else if sg.EntityRuntimeID != 100 {
		t.Fatalf("expected EntityRuntimeID 100 preserved, got %d", sg.EntityRuntimeID)
	}
}
