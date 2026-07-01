package proto924

import (
	goprotocol "github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

// SetActorData is the 924-compatible form of packet.SetActorData.
// It intentionally omits EntityProperties and Tick, which are suspected to
// break older clients when a newer backend packet is forwarded unchanged.
type SetActorData struct {
	EntityRuntimeID uint64
	EntityMetadata  goprotocol.EntityMetadata
}

func (*SetActorData) ID() uint32 {
	return packet.IDSetActorData
}

func (pk *SetActorData) Marshal(io goprotocol.IO) {
	io.Varuint64(&pk.EntityRuntimeID)
	io.EntityMetadata(&pk.EntityMetadata)
}
