package blockpalette

import "testing"

func TestNewTranslator975To924(t *testing.T) {
	src, err := ForProtocol(Protocol975)
	if err != nil {
		t.Fatal(err)
	}
	dst, err := ForProtocol(Protocol924)
	if err != nil {
		t.Fatal(err)
	}
	tr, err := NewTranslator(src, dst, "minecraft:info_update", nil)
	if err != nil {
		t.Fatal(err)
	}
	// info_update must resolve to a valid ID in 924 (used as fallback).
	if _, ok := dst.Runtime(tr.FallbackID); !ok {
		t.Fatalf("fallback ID %d is out of range in destination palette", tr.FallbackID)
	}
	t.Logf("translator ready: fallback=%d unmapped=%d/%d", tr.FallbackID, tr.UnmappedCount(), src.Len())

	// Stone must translate to a real, non-fallback ID in 924.
	stone975, ok := src.Lookup("minecraft:stone", nil)
	if !ok {
		t.Fatal("stone not in 975")
	}
	stone924Direct, ok := dst.Lookup("minecraft:stone", nil)
	if !ok {
		t.Fatal("stone not in 924")
	}
	got := tr.Translate(stone975)
	if got != stone924Direct {
		t.Fatalf("stone: translate(%d) = %d, want %d", stone975, got, stone924Direct)
	}
	if got == tr.FallbackID {
		t.Fatal("stone should not have hit the fallback")
	}

	// Out-of-range → fallback.
	if tr.Translate(uint32(src.Len()) + 100) != tr.FallbackID {
		t.Fatal("out-of-range should return fallback")
	}
}
