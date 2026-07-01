package session

import (
	"fmt"
	"sync"

	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

// packetTrace keeps a compact summary of the latest packet events in a session
// so disconnects can be correlated with the last packets seen by the proxy.
type packetTrace struct {
	mu sync.Mutex

	lastClientRead         string
	lastServerRead         string
	lastClientTranslation  string
	lastBackendTranslation string
	lastClientWrite        string
	lastBackendWrite       string
	recent                 []string
	logged                 bool
}

func newPacketTrace() *packetTrace {
	return &packetTrace{}
}

func (t *packetTrace) recordClientRead(pk packet.Packet) {
	t.record(func() {
		t.lastClientRead = packetTraceSummary(pk)
		t.pushRecent("C→S read=" + packetTraceSummary(pk))
	})
}

func (t *packetTrace) recordServerRead(pk packet.Packet) {
	t.record(func() {
		t.lastServerRead = packetTraceSummary(pk)
		t.pushRecent("S→C read=" + packetTraceSummary(pk))
	})
}

func (t *packetTrace) recordClientTranslation(in packet.Packet, out []packet.Packet) {
	t.record(func() {
		t.lastClientTranslation = translationLabel(in, out)
		t.pushRecent("S→C translated=" + translationLabel(in, out))
	})
}

func (t *packetTrace) recordBackendTranslation(in packet.Packet, out []packet.Packet) {
	t.record(func() {
		t.lastBackendTranslation = translationLabel(in, out)
		t.pushRecent("C→S translated=" + translationLabel(in, out))
	})
}

func (t *packetTrace) recordClientWrite(pk packet.Packet) {
	t.record(func() {
		t.lastClientWrite = packetTraceSummary(pk)
		t.pushRecent("S→C written=" + packetTraceSummary(pk))
	})
}

func (t *packetTrace) recordBackendWrite(pk packet.Packet) {
	t.record(func() {
		t.lastBackendWrite = packetTraceSummary(pk)
		t.pushRecent("C→S written=" + packetTraceSummary(pk))
	})
}

func (t *packetTrace) snapshotAndMarkLogged() (string, bool) {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.logged {
		return "", false
	}
	t.logged = true

	return fmt.Sprintf(
		"trace: last C→S read=%s, last C→S translated=%s, last C→S written=%s, last S→C read=%s, last S→C translated=%s, last S→C written=%s, recent=[%s]",
		emptyFallback(t.lastClientRead),
		emptyFallback(t.lastBackendTranslation),
		emptyFallback(t.lastBackendWrite),
		emptyFallback(t.lastServerRead),
		emptyFallback(t.lastClientTranslation),
		emptyFallback(t.lastClientWrite),
		emptyFallback(stringsJoin(t.recent, " | ")),
	), true
}

func (t *packetTrace) record(update func()) {
	t.mu.Lock()
	defer t.mu.Unlock()
	update()
}

func (t *packetTrace) pushRecent(entry string) {
	const recentLimit = 12
	t.recent = append(t.recent, entry)
	if len(t.recent) > recentLimit {
		copy(t.recent, t.recent[len(t.recent)-recentLimit:])
		t.recent = t.recent[:recentLimit]
	}
}

func packetLabel(pk packet.Packet) string {
	if pk == nil {
		return "nil"
	}
	return fmt.Sprintf("%T(ID=%d)", pk, pk.ID())
}

func translationLabel(in packet.Packet, out []packet.Packet) string {
	if len(out) == 0 {
		return fmt.Sprintf("%s -> drop", packetTraceSummary(in))
	}
	if len(out) == 1 {
		return fmt.Sprintf("%s -> %s", packetTraceSummary(in), packetTraceSummary(out[0]))
	}
	return fmt.Sprintf("%s -> fanout(%d,%s)", packetTraceSummary(in), len(out), packetTraceSummary(out[len(out)-1]))
}

func emptyFallback(v string) string {
	if v == "" {
		return "none"
	}
	return v
}
