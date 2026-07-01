package blockpalette

import "fmt"

// Translator maps runtime IDs from a source palette to a destination palette
// using (name, states) as the join key.
type Translator struct {
	src *Palette
	dst *Palette
	// table[srcRuntimeID] = dstRuntimeID or FallbackID when not translatable.
	table []uint32
	// FallbackID is used when a source state has no match in the destination
	// palette. Callers should set it to something visually obvious (e.g.
	// minecraft:info_update) before Translate is called.
	FallbackID uint32
	// unmapped counts source IDs that fell back; useful for diagnostics.
	unmapped int
}

// NewTranslator builds a translation table src → dst. The fallback name is
// looked up in dst; if it's missing the function fails.
func NewTranslator(src, dst *Palette, fallbackName string, fallbackStates map[string]any) (*Translator, error) {
	fallback, ok := dst.Lookup(fallbackName, fallbackStates)
	if !ok {
		return nil, fmt.Errorf("fallback block %q not found in destination palette", fallbackName)
	}
	t := &Translator{
		src:        src,
		dst:        dst,
		table:      make([]uint32, src.Len()),
		FallbackID: fallback,
	}
	for id := 0; id < src.Len(); id++ {
		s := src.states[id]
		if dstID, ok := dst.Lookup(s.Name, s.States); ok {
			t.table[id] = dstID
			continue
		}
		// Fallback: try to find the same block name without state matching.
		// This handles cases where properties were renamed but the block still exists.
		if dstID, ok := dst.lookupByName(s.Name); ok {
			t.table[id] = dstID
			continue
		}
		t.table[id] = fallback
		t.unmapped++
	}
	return t, nil
}

// Translate returns the destination runtime ID for a source runtime ID. If
// srcID is out of range, FallbackID is returned.
func (t *Translator) Translate(srcID uint32) uint32 {
	if int(srcID) >= len(t.table) {
		return t.FallbackID
	}
	return t.table[srcID]
}

// UnmappedCount returns how many source states fell back to FallbackID during
// table construction.
func (t *Translator) UnmappedCount() int { return t.unmapped }

// lookupByName returns any runtime ID sharing the given block name.
// Used as a fuzzy fallback when exact (name, states) lookup misses.
func (p *Palette) lookupByName(name string) (uint32, bool) {
	// Linear scan; acceptable since NewTranslator runs once at init.
	for id, s := range p.states {
		if s.Name == name {
			return uint32(id), true
		}
	}
	return 0, false
}
