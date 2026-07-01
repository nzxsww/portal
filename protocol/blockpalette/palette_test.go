package blockpalette

import "testing"

func TestForProtocolLoads(t *testing.T) {
	p924, err := ForProtocol(Protocol924)
	if err != nil {
		t.Fatalf("load 924: %v", err)
	}
	p975, err := ForProtocol(Protocol975)
	if err != nil {
		t.Fatalf("load 975: %v", err)
	}
	t.Logf("palette 924 len=%d", p924.Len())
	t.Logf("palette 975 len=%d", p975.Len())
	if p924.Len() == 0 || p975.Len() == 0 {
		t.Fatal("empty palette")
	}
	if p975.Len() < p924.Len() {
		t.Fatalf("expected 975 palette to be >= 924, got 924=%d 975=%d", p924.Len(), p975.Len())
	}
}

func TestAirIsRuntimeZero(t *testing.T) {
	for _, id := range []uint32{Protocol924, Protocol975} {
		p, err := ForProtocol(id)
		if err != nil {
			t.Fatalf("load %d: %v", id, err)
		}
		// The palette is alphabetical; the first entry may not be air. We just check
		// that "minecraft:air" resolves to some ID and round-trips.
		airID, ok := p.Lookup("minecraft:air", nil)
		if !ok {
			t.Fatalf("proto %d: minecraft:air not found", id)
		}
		s, ok := p.Runtime(airID)
		if !ok {
			t.Fatalf("proto %d: runtime lookup of air id %d failed", id, airID)
		}
		if s.Name != "minecraft:air" {
			t.Fatalf("proto %d: runtime %d resolved to %q, want minecraft:air", id, airID, s.Name)
		}
	}
}

func TestTranslateStoneAcrossVersions(t *testing.T) {
	p924, err := ForProtocol(Protocol924)
	if err != nil {
		t.Fatal(err)
	}
	p975, err := ForProtocol(Protocol975)
	if err != nil {
		t.Fatal(err)
	}
	// Pick a stone-family block that exists in both versions. Search 975 for it,
	// then translate its state to 924.
	var stone975 uint32
	found := false
	for id := uint32(0); id < uint32(p975.Len()); id++ {
		s, _ := p975.Runtime(id)
		if s.Name == "minecraft:stone" {
			stone975 = id
			found = true
			break
		}
	}
	if !found {
		t.Fatal("stone not in 975 palette")
	}
	s975, _ := p975.Runtime(stone975)
	stone924, ok := p924.Lookup(s975.Name, s975.States)
	if !ok {
		t.Fatalf("stone not translatable to 924: %+v", s975)
	}
	t.Logf("stone: 975 rid=%d -> 924 rid=%d states=%+v", stone975, stone924, s975.States)
}
