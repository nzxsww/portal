package protocol

import "testing"

func TestResolveProtocolByIDAndVersion(t *testing.T) {
	chain := DefaultCatalog()

	id, err := chain.ResolveProtocol(924, "")
	if err != nil {
		t.Fatalf("expected explicit protocol to resolve, got error: %v", err)
	}
	if id != 924 {
		t.Fatalf("expected protocol 924, got %d", id)
	}

	id, err = chain.ResolveProtocol(0, "1.26.20")
	if err != nil {
		t.Fatalf("expected version string to resolve, got error: %v", err)
	}
	if id != 975 {
		t.Fatalf("expected protocol 975, got %d", id)
	}
}

func TestResolveProtocolRejectsUnsupportedValues(t *testing.T) {
	chain := DefaultCatalog()

	if _, err := chain.ResolveProtocol(9999, ""); err == nil {
		t.Fatal("expected unsupported protocol id to fail")
	}
	if _, err := chain.ResolveProtocol(0, "9.9.9"); err == nil {
		t.Fatal("expected unsupported version string to fail")
	}
}

func TestCandidateIDsDescending(t *testing.T) {
	ids := DefaultCatalog().CandidateIDsDescending()
	if len(ids) < 2 {
		t.Fatalf("expected at least 2 protocol ids, got %d", len(ids))
	}
	if ids[0] != 975 || ids[1] != 924 {
		t.Fatalf("expected descending ids [975 924], got %v", ids[:2])
	}
}
