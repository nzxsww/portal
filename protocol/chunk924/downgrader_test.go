package chunk924

import (
	"bytes"
	"testing"

	"github.com/paroxity/portal/protocol/blockpalette"
	"github.com/sandertv/gophertunnel/minecraft/protocol"
)

func mustTranslator(t *testing.T) *blockpalette.Translator {
	t.Helper()
	src, err := blockpalette.ForProtocol(blockpalette.Protocol975)
	if err != nil {
		t.Fatalf("load 975: %v", err)
	}
	dst, err := blockpalette.ForProtocol(blockpalette.Protocol924)
	if err != nil {
		t.Fatalf("load 924: %v", err)
	}
	tr, err := blockpalette.NewTranslator(src, dst, "minecraft:info_update", nil)
	if err != nil {
		t.Fatalf("build translator: %v", err)
	}
	return tr
}

// buildSubChunkV9 builds a synthetic subchunk in v9 network format with the
// palette entries provided. Each storage uses bitsPerIndex=1 so the packed
// indices are 512 bytes (128 uint32s) — every block points to palette index 0.
func buildSubChunkV9(yIndex int8, storagePalettes [][]uint32) []byte {
	buf := new(bytes.Buffer)
	buf.WriteByte(9)
	buf.WriteByte(byte(len(storagePalettes)))
	buf.WriteByte(byte(yIndex))
	for _, palette := range storagePalettes {
		// header: bitsPerIndex=1, network=1 → 0x03
		buf.WriteByte(0x03)
		// 128 zero uint32s (512 bytes) — all indices point to palette entry 0.
		buf.Write(make([]byte, 512))
		_ = protocol.WriteVarint32(buf, int32(len(palette)))
		for _, id := range palette {
			_ = protocol.WriteVarint32(buf, int32(id))
		}
	}
	return buf.Bytes()
}

func TestDowngradeRewritesStonePalette(t *testing.T) {
	tr := mustTranslator(t)
	src975, _ := blockpalette.ForProtocol(blockpalette.Protocol975)
	dst924, _ := blockpalette.ForProtocol(blockpalette.Protocol924)

	stone975, ok := src975.Lookup("minecraft:stone", nil)
	if !ok {
		t.Fatal("stone missing in 975")
	}
	stone924, ok := dst924.Lookup("minecraft:stone", nil)
	if !ok {
		t.Fatal("stone missing in 924")
	}
	air975, _ := src975.Lookup("minecraft:air", nil)
	air924, _ := dst924.Lookup("minecraft:air", nil)

	// Single storage with two palette entries: stone and air.
	payload := buildSubChunkV9(4, [][]uint32{{stone975, air975}})

	d := New(tr)
	out, err := d.Downgrade(payload, 1)
	if err != nil {
		t.Fatalf("downgrade: %v", err)
	}

	// Verify: envelope + indices unchanged, palette values remapped.
	// The header (version byte, storage count, y-index) is 3 bytes; then storage header (1) + indices (512) = 516 bytes before the varint palette count.
	envelopeLen := 3 + 1 + 512
	if len(out) < envelopeLen {
		t.Fatalf("output too short: %d", len(out))
	}
	if !bytes.Equal(out[:envelopeLen], payload[:envelopeLen]) {
		t.Fatalf("envelope + indices should match; got %x want %x", out[:envelopeLen], payload[:envelopeLen])
	}

	// Decode the trailing palette from the output and check it maps to 924 IDs.
	tail := bytes.NewBuffer(out[envelopeLen:])
	var count int32
	if err := protocol.Varint32(tail, &count); err != nil {
		t.Fatalf("read count: %v", err)
	}
	if count != 2 {
		t.Fatalf("palette count = %d, want 2", count)
	}
	var got [2]int32
	if err := protocol.Varint32(tail, &got[0]); err != nil {
		t.Fatal(err)
	}
	if err := protocol.Varint32(tail, &got[1]); err != nil {
		t.Fatal(err)
	}
	if uint32(got[0]) != stone924 || uint32(got[1]) != air924 {
		t.Fatalf("palette = [%d, %d], want [%d, %d] (stone924=%d air924=%d)",
			got[0], got[1], stone924, air924, stone924, air924)
	}
	t.Logf("stone: 975 rid=%d → 924 rid=%d; air: 975 rid=%d → 924 rid=%d", stone975, got[0], air975, got[1])
}

func TestDowngradeSingleValueStorage(t *testing.T) {
	// bitsPerIndex=0 means the entire subchunk is one block, with no packed
	// indices and no explicit palette count.
	tr := mustTranslator(t)
	src975, _ := blockpalette.ForProtocol(blockpalette.Protocol975)
	air975, _ := src975.Lookup("minecraft:air", nil)

	buf := new(bytes.Buffer)
	buf.WriteByte(9)          // version
	buf.WriteByte(1)          // storage count
	yIndex := int8(-4)
	buf.WriteByte(byte(yIndex)) // y-index
	buf.WriteByte(0x01)       // bitsPerIndex=0, network=1
	_ = protocol.WriteVarint32(buf, int32(air975))

	d := New(tr)
	out, err := d.Downgrade(buf.Bytes(), 1)
	if err != nil {
		t.Fatalf("downgrade single-value: %v", err)
	}
	// Envelope: ver(1) + count(1) + yIndex(1) + header(1) = 4 bytes then single varint palette entry.
	if len(out) < 5 {
		t.Fatalf("output too short: %d", len(out))
	}
	if !bytes.Equal(out[:4], buf.Bytes()[:4]) {
		t.Fatalf("envelope mismatch")
	}
	tail := bytes.NewBuffer(out[4:])
	var v int32
	if err := protocol.Varint32(tail, &v); err != nil {
		t.Fatal(err)
	}
	dst924, _ := blockpalette.ForProtocol(blockpalette.Protocol924)
	air924, _ := dst924.Lookup("minecraft:air", nil)
	if uint32(v) != air924 {
		t.Fatalf("single-value palette = %d, want %d", v, air924)
	}
}

func TestDowngradeMultiSubChunk(t *testing.T) {
	// Two v9 subchunks concatenated, each with a single stone-only palette.
	tr := mustTranslator(t)
	src975, _ := blockpalette.ForProtocol(blockpalette.Protocol975)
	stone975, _ := src975.Lookup("minecraft:stone", nil)

	one := buildSubChunkV9(0, [][]uint32{{stone975}})
	two := buildSubChunkV9(1, [][]uint32{{stone975}})
	payload := append(append([]byte{}, one...), two...)

	// Add a fake "tail" (biomes etc.) that must be passed through verbatim.
	tail := []byte{0xde, 0xad, 0xbe, 0xef}
	payload = append(payload, tail...)

	d := New(tr)
	out, err := d.Downgrade(payload, 2)
	if err != nil {
		t.Fatalf("downgrade: %v", err)
	}
	if !bytes.HasSuffix(out, tail) {
		t.Fatalf("tail bytes were lost; got last=%x", out[len(out)-4:])
	}
}
