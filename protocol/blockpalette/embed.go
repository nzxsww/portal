package blockpalette

import (
	_ "embed"
	"fmt"
	"sync"
)

//go:embed data/bedrock-1.26.0/canonical_block_states.nbt
var raw1_26_0 []byte

//go:embed data/bedrock-1.26.20/canonical_block_states.nbt
var raw1_26_20 []byte

// Well-known protocol version constants.
const (
	Protocol924 uint32 = 924 // Bedrock 1.26.0
	Protocol975 uint32 = 975 // Bedrock 1.26.20
)

var (
	loadOnce sync.Once
	loadErr  error
	byProto  map[uint32]*Palette
)

// ForProtocol returns the palette for the given protocol version, loading
// embedded data on first use. Callers must not mutate the returned palette.
func ForProtocol(id uint32) (*Palette, error) {
	loadOnce.Do(loadAll)
	if loadErr != nil {
		return nil, loadErr
	}
	p, ok := byProto[id]
	if !ok {
		return nil, fmt.Errorf("no embedded palette for protocol %d", id)
	}
	return p, nil
}

func loadAll() {
	byProto = make(map[uint32]*Palette, 2)
	sources := []struct {
		id  uint32
		raw []byte
	}{
		{Protocol924, raw1_26_0},
		{Protocol975, raw1_26_20},
	}
	for _, s := range sources {
		p, err := Load(s.raw)
		if err != nil {
			loadErr = fmt.Errorf("load palette %d: %w", s.id, err)
			return
		}
		byProto[s.id] = p
	}
}
