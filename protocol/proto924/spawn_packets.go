package proto924

import (
	"github.com/go-gl/mathgl/mgl32"
	goprotocol "github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

// PlaySound is the 924-compatible form of packet.PlaySound without the optional Handle field.
type PlaySound struct {
	SoundName string
	Position  mgl32.Vec3
	Volume    float32
	Pitch     float32
}

func (*PlaySound) ID() uint32 { return packet.IDPlaySound }

func (pk *PlaySound) Marshal(io goprotocol.IO) {
	io.String(&pk.SoundName)
	io.SoundPos(&pk.Position)
	io.Float32(&pk.Volume)
	io.Float32(&pk.Pitch)
}

func downgradePlaySound(pk *packet.PlaySound) *PlaySound {
	return &PlaySound{
		SoundName: pk.SoundName,
		Position:  pk.Position,
		Volume:    pk.Volume,
		Pitch:     pk.Pitch,
	}
}

// ActorEvent is the 924-compatible form of packet.ActorEvent without FireAtPosition.
type ActorEvent struct {
	EntityRuntimeID uint64
	EventType       byte
	EventData       int32
}

func (*ActorEvent) ID() uint32 { return packet.IDActorEvent }

func (pk *ActorEvent) Marshal(io goprotocol.IO) {
	io.Varuint64(&pk.EntityRuntimeID)
	io.Uint8(&pk.EventType)
	io.Varint32(&pk.EventData)
}

func downgradeActorEvent(pk *packet.ActorEvent) *ActorEvent {
	return &ActorEvent{
		EntityRuntimeID: pk.EntityRuntimeID,
		EventType:       pk.EventType,
		EventData:       pk.EventData,
	}
}

// LevelSoundEvent is the 924-compatible form of packet.LevelSoundEvent without FireAtPosition.
type LevelSoundEvent struct {
	SoundType              uint32
	Position               mgl32.Vec3
	ExtraData              int32
	EntityType             string
	BabyMob                bool
	DisableRelativeVolume  bool
	EntityUniqueID         int64
}

func (*LevelSoundEvent) ID() uint32 { return packet.IDLevelSoundEvent }

func (pk *LevelSoundEvent) Marshal(io goprotocol.IO) {
	io.Varuint32(&pk.SoundType)
	io.Vec3(&pk.Position)
	io.Varint32(&pk.ExtraData)
	io.String(&pk.EntityType)
	io.Bool(&pk.BabyMob)
	io.Bool(&pk.DisableRelativeVolume)
	io.Int64(&pk.EntityUniqueID)
}

func downgradeLevelSoundEvent(pk *packet.LevelSoundEvent) *LevelSoundEvent {
	return &LevelSoundEvent{
		SoundType:             pk.SoundType,
		Position:              pk.Position,
		ExtraData:             pk.ExtraData,
		EntityType:            pk.EntityType,
		BabyMob:               pk.BabyMob,
		DisableRelativeVolume: pk.DisableRelativeVolume,
		EntityUniqueID:        pk.EntityUniqueID,
	}
}

// UpdateClientInputLocks is the 924-compatible form with the legacy Position field.
type UpdateClientInputLocks struct {
	Locks    uint32
	Position mgl32.Vec3
}

func (*UpdateClientInputLocks) ID() uint32 { return packet.IDUpdateClientInputLocks }

func (pk *UpdateClientInputLocks) Marshal(io goprotocol.IO) {
	io.Varuint32(&pk.Locks)
	io.Vec3(&pk.Position)
}

func downgradeUpdateClientInputLocks(pk *packet.UpdateClientInputLocks) *UpdateClientInputLocks {
	return &UpdateClientInputLocks{Locks: pk.Locks}
}
