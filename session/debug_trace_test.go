package session

import (
	"strings"
	"testing"

	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

func TestPacketTraceSnapshotContainsLatestStages(t *testing.T) {
	trace := newPacketTrace()

	clientRead := &packet.PlayerAuthInput{}
	backendRead := &packet.LevelChunk{}
	backendWritten := &packet.InventoryTransaction{}
	clientWritten := &packet.SetTime{}

	trace.recordClientRead(clientRead)
	trace.recordBackendTranslation(clientRead, []packet.Packet{backendWritten})
	trace.recordBackendWrite(backendWritten)
	trace.recordServerRead(backendRead)
	trace.recordClientTranslation(backendRead, []packet.Packet{clientWritten})
	trace.recordClientWrite(clientWritten)

	snapshot, ok := trace.snapshotAndMarkLogged()
	if !ok {
		t.Fatal("expected first snapshot to be emitted")
	}

	for _, want := range []string{
		"*packet.PlayerAuthInput",
		"*packet.InventoryTransaction",
		"*packet.LevelChunk",
		"*packet.SetTime",
		"recent=[",
		"C→S read=",
		"S→C written=",
	} {
		if !strings.Contains(snapshot, want) {
			t.Fatalf("snapshot %q does not contain %q", snapshot, want)
		}
	}
}

func TestPacketTraceSnapshotOnlyLogsOnce(t *testing.T) {
	trace := newPacketTrace()
	trace.recordServerRead(&packet.SetDifficulty{})

	if _, ok := trace.snapshotAndMarkLogged(); !ok {
		t.Fatal("expected first snapshot to be emitted")
	}
	if _, ok := trace.snapshotAndMarkLogged(); ok {
		t.Fatal("expected second snapshot to be suppressed")
	}
}
