// Package blockpalette loads canonical block-state palettes from pmmp/BedrockData
// dumps and exposes a runtime-ID → (name, states) lookup plus the inverse.
//
// The palette file is a sequence of NBT compounds (NetworkLittleEndian) each with
// {name: string, states: compound, version: int32}. Position in the sequence is
// the network runtime ID.
package blockpalette

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"

	"github.com/sandertv/gophertunnel/minecraft/nbt"
)

// State describes a single block variant in the canonical palette.
type State struct {
	Name    string
	States  map[string]any
	Version int32
}

// Palette is an ordered list of States; the index of a State is its runtime ID.
type Palette struct {
	states []State
	// index maps stateKey(name, states) → runtime ID for reverse lookup.
	index map[string]uint32
}

// Load parses a canonical_block_states.nbt payload and returns the Palette.
func Load(data []byte) (*Palette, error) {
	dec := nbt.NewDecoderWithEncoding(bytes.NewReader(data), nbt.NetworkLittleEndian)
	p := &Palette{index: make(map[string]uint32, 8192)}
	for {
		var entry struct {
			Name    string         `nbt:"name"`
			States  map[string]any `nbt:"states"`
			Version int32          `nbt:"version"`
		}
		if err := dec.Decode(&entry); err != nil {
			if errors.Is(err, io.EOF) || isBufferOverrunAtStart(err) {
				break
			}
			return nil, fmt.Errorf("decode palette entry %d: %w", len(p.states), err)
		}
		s := State{Name: entry.Name, States: entry.States, Version: entry.Version}
		key := stateKey(s.Name, s.States)
		if _, dup := p.index[key]; !dup {
			p.index[key] = uint32(len(p.states))
		}
		p.states = append(p.states, s)
	}
	if len(p.states) == 0 {
		return nil, fmt.Errorf("empty palette")
	}
	return p, nil
}

// isBufferOverrunAtStart returns true when the NBT decoder failed reading the
// tag header of a new record — i.e. we hit EOF cleanly between records rather
// than mid-record.
func isBufferOverrunAtStart(err error) bool {
	var over nbt.BufferOverrunError
	if !errors.As(err, &over) {
		return false
	}
	return over.Op == "ReadTag" || over.Op == "ReadByte"
}

// Len returns the number of registered block states.
func (p *Palette) Len() int { return len(p.states) }

// Runtime returns the block state at the given runtime ID.
func (p *Palette) Runtime(id uint32) (State, bool) {
	if int(id) >= len(p.states) {
		return State{}, false
	}
	return p.states[id], true
}

// Lookup returns the runtime ID for a given (name, states) tuple.
func (p *Palette) Lookup(name string, states map[string]any) (uint32, bool) {
	id, ok := p.index[stateKey(name, states)]
	return id, ok
}

// stateKey builds a deterministic string key for (name, states). It's used both
// at load time to index entries and at lookup time to find matches. Order of
// state keys is normalized by sorting.
func stateKey(name string, states map[string]any) string {
	if len(states) == 0 {
		return name + "|"
	}
	keys := make([]string, 0, len(states))
	for k := range states {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	b.Grow(len(name) + 1 + len(keys)*16)
	b.WriteString(name)
	b.WriteByte('|')
	for i, k := range keys {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(k)
		b.WriteByte('=')
		writeValue(&b, states[k])
	}
	return b.String()
}

func writeValue(b *strings.Builder, v any) {
	switch x := v.(type) {
	case string:
		b.WriteString(x)
	case bool:
		if x {
			b.WriteByte('t')
		} else {
			b.WriteByte('f')
		}
	case int32:
		b.WriteString(strconv.FormatInt(int64(x), 10))
	case int64:
		b.WriteString(strconv.FormatInt(x, 10))
	case byte:
		// NBT byte values often surface as byte or int8; treat them numerically.
		b.WriteString(strconv.FormatInt(int64(x), 10))
	case int8:
		b.WriteString(strconv.FormatInt(int64(x), 10))
	case int16:
		b.WriteString(strconv.FormatInt(int64(x), 10))
	case int:
		b.WriteString(strconv.Itoa(x))
	default:
		fmt.Fprintf(b, "%v", v)
	}
}
