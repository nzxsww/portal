package session

import (
	"strconv"
	"strings"

	goprotocol "github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

type debugChunkMode struct {
	mode string
	cap  int
	seen int
}

func newDebugChunkMode(value string) debugChunkMode {
	value = strings.TrimSpace(strings.ToLower(value))
	if value == "" || value == "off" || value == "0" {
		return debugChunkMode{}
	}
	if value == "drop" || value == "empty" {
		return debugChunkMode{mode: value}
	}
	if strings.HasPrefix(value, "cap:") {
		n, err := strconv.Atoi(strings.TrimPrefix(value, "cap:"))
		if err == nil && n >= 0 {
			return debugChunkMode{mode: "cap", cap: n}
		}
	}
	return debugChunkMode{}
}

func (m debugChunkMode) enabled() bool {
	return m.mode != ""
}

func (m *debugChunkMode) handle(pk *packet.LevelChunk) (packet.Packet, bool, string) {
	if pk == nil || m.mode == "" {
		return pk, true, ""
	}
	m.seen++
	switch m.mode {
	case "drop":
		return nil, false, "drop"
	case "empty":
		return emptyLevelChunk(pk), true, "empty"
	case "cap":
		if m.seen > m.cap {
			return nil, false, "cap"
		}
	}
	return pk, true, ""
}

func emptyLevelChunk(pk *packet.LevelChunk) *packet.LevelChunk {
	return &packet.LevelChunk{
		Position:      pk.Position,
		Dimension:     pk.Dimension,
		SubChunkCount: 1,
		RawPayload:    append([]byte(nil), emptyChunk(pk.Dimension)...),
	}
}

func chunkPositionLabel(pos goprotocol.ChunkPos) string {
	return strconv.FormatInt(int64(pos[0]), 10) + "," + strconv.FormatInt(int64(pos[1]), 10)
}
