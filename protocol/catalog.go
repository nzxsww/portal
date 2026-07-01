package protocol

import (
	"github.com/paroxity/portal/protocol/proto924"
	"github.com/paroxity/portal/protocol/proto975"
)

// DefaultCatalog returns the currently supported Bedrock protocol catalog.
func DefaultCatalog() *Chain {
	return newCatalog(false)
}

// DebugCatalog returns the supported protocol catalog with verbose protocol conversion logging
// enabled for the older protocol implementations.
func DebugCatalog() *Chain {
	return newCatalog(true)
}

func newCatalog(debugConvert bool) *Chain {
	p924 := proto924.Protocol{}
	if debugConvert {
		p924.DebugConvert = true
	}
	return NewChain(
		p924,
		proto975.Protocol{},
	)
}
