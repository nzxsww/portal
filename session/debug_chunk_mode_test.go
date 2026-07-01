package session

import (
	"testing"

	goprotocol "github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

func TestDebugChunkModeDropSkipsLevelChunks(t *testing.T) {
	mode := newDebugChunkMode("drop")
	out, write, action := mode.handle(&packet.LevelChunk{})
	if out != nil {
		t.Fatalf("expected dropped chunk to return nil, got %T", out)
	}
	if write {
		t.Fatal("expected drop mode not to write the chunk")
	}
	if action != "drop" {
		t.Fatalf("expected drop action, got %q", action)
	}
}

func TestDebugChunkModeEmptyReplacesRawPayload(t *testing.T) {
	mode := newDebugChunkMode("empty")
	in := &packet.LevelChunk{
		Position:      goprotocol.ChunkPos{8, -3},
		Dimension:     packet.DimensionOverworld,
		SubChunkCount: 24,
		RawPayload:    []byte{1, 2, 3},
	}
	out, write, action := mode.handle(in)
	if !write {
		t.Fatal("expected empty mode to write the replacement chunk")
	}
	if action != "empty" {
		t.Fatalf("expected empty action, got %q", action)
	}
	chunk, ok := out.(*packet.LevelChunk)
	if !ok {
		t.Fatalf("expected LevelChunk, got %T", out)
	}
	if chunk.Position != in.Position || chunk.Dimension != in.Dimension || chunk.SubChunkCount != 1 {
		t.Fatalf("replacement did not preserve chunk envelope: %#v", chunk)
	}
	if len(chunk.RawPayload) == 0 || string(chunk.RawPayload) == string(in.RawPayload) {
		t.Fatalf("expected replacement payload, got %v", chunk.RawPayload)
	}
}

func TestDebugChunkModeCapAllowsOnlyConfiguredCount(t *testing.T) {
	mode := newDebugChunkMode("cap:2")
	for i := 0; i < 2; i++ {
		if _, write, _ := mode.handle(&packet.LevelChunk{}); !write {
			t.Fatalf("chunk %d should be allowed", i+1)
		}
	}
	if _, write, action := mode.handle(&packet.LevelChunk{}); write || action != "cap" {
		t.Fatalf("third chunk should be capped, write=%v action=%q", write, action)
	}
}
