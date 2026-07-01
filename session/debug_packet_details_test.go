package session

import (
	"strings"
	"testing"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/paroxity/portal/protocol/proto924"
	"github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

func TestPacketTraceSummaryIncludesActorMetadataValues(t *testing.T) {
	pk := &packet.SetActorData{
		EntityRuntimeID: 42,
		EntityMetadata: protocol.EntityMetadata{
			7:  int16(5),
			12: "hello",
		},
	}

	got := packetTraceSummary(pk)
	if !strings.Contains(got, "*packet.SetActorData(ID=39)") {
		t.Fatalf("summary missing packet label: %q", got)
	}
	if !strings.Contains(got, "runtime=42") {
		t.Fatalf("summary missing runtime: %q", got)
	}
	if !strings.Contains(got, "7:int16=5") {
		t.Fatalf("summary missing numeric metadata value: %q", got)
	}
	if !strings.Contains(got, "12:string=\"hello\"") {
		t.Fatalf("summary missing string metadata value: %q", got)
	}
}

func TestPacketTraceSummaryIncludesChunkDetails(t *testing.T) {
	pk := &packet.LevelChunk{
		Position:      protocol.ChunkPos{2, 3},
		Dimension:     1,
		SubChunkCount: 4,
		CacheEnabled:  true,
		BlobHashes:    []uint64{1, 2, 3, 4, 5},
		RawPayload:    []byte{1, 2, 3},
	}

	got := packetTraceSummary(pk)
	for _, want := range []string{
		"*packet.LevelChunk(ID=58)",
		"pos=(2,3)",
		"dim=1",
		"subchunks=4",
		"cache=true",
		"blobs=5",
		"raw=3",
		"rawHead=010203",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("summary missing %q: %q", want, got)
		}
	}
}

func TestPacketTraceSummaryHandlesProto924SetActorData(t *testing.T) {
	pk := &proto924.SetActorData{
		EntityRuntimeID: 77,
		EntityMetadata: protocol.EntityMetadata{
			7: int16(366),
		},
	}

	got := packetTraceSummary(pk)
	if !strings.Contains(got, "runtime=77") {
		t.Fatalf("summary missing runtime: %q", got)
	}
	if !strings.Contains(got, "7:int16=366") {
		t.Fatalf("summary missing metadata detail: %q", got)
	}
}

func TestPacketTraceSummaryIncludesPlayerAuthInputDetails(t *testing.T) {
	input := packet.PlayerAuthInput{
		Tick:             42,
		Position:         mgl32.Vec3{1, 2, 3},
		MoveVector:       mgl32.Vec2{4, 5},
		RawMoveVector:    mgl32.Vec2{6, 7},
		InputMode:        packet.InputModeTouch,
		PlayMode:         packet.PlayModeNormal,
		InteractionModel: packet.InteractionModelCrosshair,
	}
	input.InputData = protocol.NewBitset(packet.PlayerAuthInputBitsetSize)
	input.InputData.Set(packet.InputFlagJumping)
	input.InputData.Set(packet.InputFlagPerformBlockActions)

	got := packetTraceSummary(&input)
	for _, want := range []string{
		"*packet.PlayerAuthInput(ID=144)",
		"tick=42",
		"pos=(1.00,2.00,3.00)",
		"move=(4.00,5.00)",
		"raw=(6.00,7.00)",
		"inputMode=2",
		"playMode=0",
		"interaction=1",
		"flags=jumping,blockActions",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("summary missing %q: %q", want, got)
		}
	}
}

func TestPacketTraceSummaryIncludesStartGameMovementDetails(t *testing.T) {
	pk := &packet.StartGame{
		EntityRuntimeID: 7,
		EntityUniqueID:  8,
		PlayerGameMode:  1,
		PlayerPosition:  mgl32.Vec3{9, 10, 11},
		Dimension:       0,
		PlayerMovementSettings: protocol.PlayerMovementSettings{
			RewindHistorySize:                12,
			ServerAuthoritativeBlockBreaking: true,
		},
		ServerAuthoritativeInventory: true,
		ClientSideGeneration:         true,
		UseBlockNetworkIDHashes:      true,
		ServerAuthoritativeSound:     false,
	}

	got := packetTraceSummary(pk)
	for _, want := range []string{
		"*packet.StartGame(ID=11)",
		"movement=(rewind=12 blockBreaking=true)",
		"authInv=true",
		"clientSideGen=true",
		"blockHashes=true",
		"authSound=false",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("summary missing %q: %q", want, got)
		}
	}
}

func TestPacketShouldLogDetailSkipsChunkSpam(t *testing.T) {
	if packetShouldLogDetail(&packet.LevelChunk{}) {
		t.Fatal("LevelChunk should not be emitted as a detailed live trace packet")
	}
	if !packetShouldLogDetail(&packet.SetActorData{}) {
		t.Fatal("SetActorData should be emitted as a detailed live trace packet")
	}
}
