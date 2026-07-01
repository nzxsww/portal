package protocol

import (
	"testing"

	"github.com/sandertv/gophertunnel/minecraft"
)

func TestPrepareGameDataDowngrades924Client(t *testing.T) {
	input := minecraft.GameData{
		BaseGameVersion:         "1.26.20",
		UseBlockNetworkIDHashes: true,
		ChunkRadius:             16,
		PlayerPermissions:       2,
	}
	got := PrepareGameData(924, 975, input)

	if got.BaseGameVersion != "" {
		t.Fatalf("expected BaseGameVersion to be cleared, got %q", got.BaseGameVersion)
	}
	if got.Dimensions != nil {
		t.Fatal("expected Dimensions to be cleared for 924 downgrade")
	}
	if got.UseBlockNetworkIDHashes != input.UseBlockNetworkIDHashes {
		t.Fatalf("expected UseBlockNetworkIDHashes %v, got %v", input.UseBlockNetworkIDHashes, got.UseBlockNetworkIDHashes)
	}
	if got.ChunkRadius != 8 {
		t.Fatalf("expected ChunkRadius 8, got %d", got.ChunkRadius)
	}
}

func TestPrepareGameDataKeepsSameVersionIdentity(t *testing.T) {
	input := minecraft.GameData{
		BaseGameVersion:         "1.26.20",
		UseBlockNetworkIDHashes: true,
		ChunkRadius:             16,
		PlayerPermissions:       2,
	}
	got := PrepareGameData(975, 975, input)

	if got.BaseGameVersion != input.BaseGameVersion {
		t.Fatalf("expected BaseGameVersion %q, got %q", input.BaseGameVersion, got.BaseGameVersion)
	}
	if got.ChunkRadius != input.ChunkRadius {
		t.Fatalf("expected ChunkRadius %d, got %d", input.ChunkRadius, got.ChunkRadius)
	}
}
