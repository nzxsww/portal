package proto924

import (
	goprotocol "github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

// InventorySlot is a protocol 924-compatible version of packet.InventorySlot.
// Protocol 975 wrapped Container and StorageItem in protocol.Optional.
// Protocol 924 uses non-optional fields for these.
type InventorySlot struct {
	WindowID    uint32
	Slot        uint32
	Container   goprotocol.FullContainerName
	StorageItem goprotocol.ItemInstance
	NewItem     goprotocol.ItemInstance
}

// ID returns the packet ID for InventorySlot.
func (*InventorySlot) ID() uint32 {
	return packet.IDInventorySlot
}

// Marshal reads/writes the packet fields using protocol 924 wire format.
func (pk *InventorySlot) Marshal(r goprotocol.IO) {
	r.Varuint32(&pk.WindowID)
	r.Varuint32(&pk.Slot)
	goprotocol.Single(r, &pk.Container)
	r.ItemInstance(&pk.StorageItem)
	r.ItemInstance(&pk.NewItem)
}

// downgradeInventorySlot converts a modern packet.InventorySlot (protocol 975) to a protocol 924 InventorySlot.
func downgradeInventorySlot(pk *packet.InventorySlot) *InventorySlot {
	var container goprotocol.FullContainerName
	if c, ok := pk.Container.Value(); ok {
		container = c
	}
	var storageItem goprotocol.ItemInstance
	if s, ok := pk.StorageItem.Value(); ok {
		storageItem = s
	}
	return &InventorySlot{
		WindowID:    pk.WindowID,
		Slot:        pk.Slot,
		Container:   container,
		StorageItem: storageItem,
		NewItem:     pk.NewItem,
	}
}

// upgradeInventorySlot converts a protocol 924 InventorySlot to a modern packet.InventorySlot (protocol 975).
func upgradeInventorySlot(pk *InventorySlot) *packet.InventorySlot {
	return &packet.InventorySlot{
		WindowID:    pk.WindowID,
		Slot:        pk.Slot,
		Container:   goprotocol.Option(pk.Container),
		StorageItem: goprotocol.Option(pk.StorageItem),
		NewItem:     pk.NewItem,
	}
}

// compile-time interface check
var _ packet.Packet = (*InventorySlot)(nil)
