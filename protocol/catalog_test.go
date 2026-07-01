package protocol

import (
	"testing"

	"github.com/paroxity/portal/protocol/proto924"
)

func TestDebugCatalogEnablesProto924ConversionTracing(t *testing.T) {
	c := DebugCatalog()

	entry, ok := c.Lookup(924)
	if !ok {
		t.Fatal("expected protocol 924 in debug catalog")
	}

	p924, ok := entry.(proto924.Protocol)
	if !ok {
		t.Fatalf("expected proto924.Protocol, got %T", entry)
	}
	if !p924.DebugConvert {
		t.Fatal("expected DebugConvert enabled in debug catalog")
	}
}
