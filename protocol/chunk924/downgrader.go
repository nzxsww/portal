// Package chunk924 downgrades LevelChunk payloads written in protocol 975
// (Bedrock 1.26.20) subchunk format into the equivalent bytes readable by a
// 1.26.0-family client (protocol 924).
//
// It parses each subchunk's paletted storages, remaps every runtime ID in the
// local palette via the shared blockpalette.Translator, and re-serialises with
// the same version byte / storage count / Y-index layout so the wire envelope
// stays valid.
//
// Only paletted storages that use a network encoding (bit 0 of the header set)
// are handled. Disk encoding is not expected on the wire and returns an error.
package chunk924

import (
	"bytes"
	"encoding/binary"
	"fmt"

	"github.com/paroxity/portal/protocol/blockpalette"
	"github.com/sandertv/gophertunnel/minecraft/protocol"
)

const (
	// SubChunkVersion is the layered format currently in use on 1.26.x.
	SubChunkVersion = 9

	// networkFlag is set on the header of each paletted storage when it uses
	// network encoding (varint-encoded palette values).
	networkFlag byte = 0x01
	// samePaletteAsPrevious is the special header value that says "use the
	// same palette as the previous storage in this sub-chunk". Only valid for
	// biome palettes, but we accept it defensively on block palettes too.
	samePaletteAsPrevious byte = 0x7f << 1
)

// Downgrader converts subchunk payloads from source → destination protocol.
type Downgrader struct {
	blocks *blockpalette.Translator
}

// New builds a Downgrader that uses the provided block-state translator.
func New(t *blockpalette.Translator) *Downgrader {
	return &Downgrader{blocks: t}
}

// Downgrade takes the RawPayload of a LevelChunk (as sent by the source
// protocol) and returns the re-serialised payload for the destination protocol.
// `subChunkCount` mirrors the LevelChunk field of the same name.
//
// If any subchunk cannot be parsed, the original payload is returned unchanged
// alongside the error. Callers should log and fall back to passing the packet
// through — a malformed chunk we produce is worse than the original.
func (d *Downgrader) Downgrade(payload []byte, subChunkCount uint32) ([]byte, error) {
	in := bytes.NewBuffer(payload)
	out := bytes.NewBuffer(make([]byte, 0, len(payload)))

	for i := uint32(0); i < subChunkCount; i++ {
		if err := d.rewriteSubChunk(in, out); err != nil {
			return payload, fmt.Errorf("subchunk %d: %w", i, err)
		}
	}
	// Append remaining bytes (biomes, border blocks, block entities) verbatim.
	if _, err := out.Write(in.Bytes()); err != nil {
		return payload, fmt.Errorf("copy tail: %w", err)
	}
	return out.Bytes(), nil
}

// rewriteSubChunk consumes one sub-chunk header + storages from in and writes
// the equivalent bytes to out.
func (d *Downgrader) rewriteSubChunk(in, out *bytes.Buffer) error {
	ver, err := in.ReadByte()
	if err != nil {
		return fmt.Errorf("read version: %w", err)
	}
	if err := out.WriteByte(ver); err != nil {
		return err
	}
	switch ver {
	case 1:
		return d.rewriteStorage(in, out)
	case 8, 9:
		storageCount, err := in.ReadByte()
		if err != nil {
			return fmt.Errorf("read storage count: %w", err)
		}
		if err := out.WriteByte(storageCount); err != nil {
			return err
		}
		if ver == 9 {
			yIndex, err := in.ReadByte()
			if err != nil {
				return fmt.Errorf("read y-index: %w", err)
			}
			if err := out.WriteByte(yIndex); err != nil {
				return err
			}
		}
		for i := byte(0); i < storageCount; i++ {
			if err := d.rewriteStorage(in, out); err != nil {
				return fmt.Errorf("storage %d: %w", i, err)
			}
		}
		return nil
	default:
		return fmt.Errorf("unknown sub-chunk version %d", ver)
	}
}

// rewriteStorage handles one paletted storage: reads the header byte, copies
// the packed indices verbatim (they reference palette positions, not runtime
// IDs) and rewrites the palette values through the translator.
func (d *Downgrader) rewriteStorage(in, out *bytes.Buffer) error {
	header, err := in.ReadByte()
	if err != nil {
		return fmt.Errorf("read storage header: %w", err)
	}
	if err := out.WriteByte(header); err != nil {
		return err
	}
	if header == samePaletteAsPrevious|networkFlag || header == samePaletteAsPrevious {
		// No indices and no palette follow — the storage inherits from the
		// previous one. Nothing else to rewrite.
		return nil
	}
	if header&networkFlag == 0 {
		return fmt.Errorf("disk-encoded storage on the wire (header=0x%02x)", header)
	}
	bitsPerIndex := paletteSize(header >> 1)
	uint32Count, err := bitsPerIndex.uint32s()
	if err != nil {
		return err
	}
	byteCount := uint32Count * 4

	indices := in.Next(byteCount)
	if len(indices) != byteCount {
		return fmt.Errorf("truncated indices: want %d bytes, got %d", byteCount, len(indices))
	}
	if _, err := out.Write(indices); err != nil {
		return err
	}

	paletteCount := int32(1)
	if bitsPerIndex != 0 {
		if err := protocol.Varint32(in, &paletteCount); err != nil {
			return fmt.Errorf("read palette count: %w", err)
		}
		if paletteCount <= 0 {
			return fmt.Errorf("invalid palette count %d", paletteCount)
		}
		if err := protocol.WriteVarint32(out, paletteCount); err != nil {
			return err
		}
	}
	for i := int32(0); i < paletteCount; i++ {
		var v int32
		if err := protocol.Varint32(in, &v); err != nil {
			return fmt.Errorf("read palette entry %d: %w", i, err)
		}
		translated := d.blocks.Translate(uint32(v))
		if err := protocol.WriteVarint32(out, int32(translated)); err != nil {
			return err
		}
	}
	return nil
}

// paletteSize is a mirror of dragonfly's paletteSize with the bit-width table
// needed to compute storage sizes. Kept private and minimal.
type paletteSize byte

// uint32s returns how many uint32 words back the packed-index buffer for a
// storage with this bit width. It matches the dragonfly implementation, which
// is itself the canonical Bedrock format.
func (p paletteSize) uint32s() (int, error) {
	switch p {
	case 0:
		return 0, nil
	case 1, 2, 3, 4, 5, 6, 8, 16:
		indicesPerUint32 := 32 / int(p)
		uint32Count := 4096 / indicesPerUint32
		if p == 3 || p == 5 || p == 6 {
			uint32Count++
		}
		return uint32Count, nil
	default:
		return 0, fmt.Errorf("unsupported palette bit width %d", p)
	}
}

// Force encoding/binary import for a future extension (biome remap etc.) so
// the linter doesn't drop the dependency if we split files.
var _ = binary.LittleEndian
