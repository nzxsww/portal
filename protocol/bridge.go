package protocol

import (
	"github.com/sandertv/gophertunnel/minecraft"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

// Bridge holds the translation paths for a single client/backend pair.
type Bridge struct {
	clientID  ID
	backendID ID
	toBackend Path
	toClient  Path
}

// NewBridge creates a translation bridge between a client protocol and a backend protocol.
func NewBridge(chain *Chain, clientID, backendID ID) *Bridge {
	return &Bridge{
		clientID:  clientID,
		backendID: backendID,
		toBackend: NewPath(chain, clientID, backendID),
		toClient:  NewPath(chain, backendID, clientID),
	}
}

// ClientID returns the client-side protocol ID.
func (b *Bridge) ClientID() ID {
	return b.clientID
}

// BackendID returns the backend-side protocol ID.
func (b *Bridge) BackendID() ID {
	return b.backendID
}

// ToBackend translates a packet from the client protocol to the backend protocol.
func (b *Bridge) ToBackend(pk packet.Packet, conn *minecraft.Conn) []packet.Packet {
	if b == nil {
		return []packet.Packet{pk}
	}
	return b.toBackend.Apply(pk, conn)
}

// ToClient translates a packet from the backend protocol to the client protocol.
func (b *Bridge) ToClient(pk packet.Packet, conn *minecraft.Conn) []packet.Packet {
	if b == nil {
		return []packet.Packet{pk}
	}
	return b.toClient.Apply(pk, conn)
}
