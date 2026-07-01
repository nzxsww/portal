package proto924

import (
	"bytes"
	"testing"

	"github.com/go-gl/mathgl/mgl32"
	goprotocol "github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

func TestConvertFromLatest_SpawnPacketsUse924WireFormat(t *testing.T) {
	p := Protocol{}

	playSound := &packet.PlaySound{
		SoundName: "random.pop",
		Position:  mgl32.Vec3{1, 2, 3},
		Volume:    0.5,
		Pitch:     1,
		Handle:    goprotocol.Option(uint64(99)),
	}
	result := p.ConvertFromLatest(playSound, nil)
	if len(result) != 1 {
		t.Fatalf("PlaySound: expected 1 packet, got %d", len(result))
	}
	p924Sound, ok := result[0].(*PlaySound)
	if !ok {
		t.Fatalf("PlaySound: expected *PlaySound, got %T", result[0])
	}

	var actual, expected []byte
	p924Sound.Marshal(p.NewWriter(&readWriter{buf: &actual}, 0))

	legacy := &PlaySound{
		SoundName: playSound.SoundName,
		Position:  playSound.Position,
		Volume:    playSound.Volume,
		Pitch:     playSound.Pitch,
	}
	legacy.Marshal(p.NewWriter(&readWriter{buf: &expected}, 0))
	if !bytes.Equal(actual, expected) {
		t.Fatalf("PlaySound wire mismatch")
	}

	actorEvent := &packet.ActorEvent{
		EntityRuntimeID: 7,
		EventType:       packet.ActorEventHurt,
		EventData:       1,
		FireAtPosition:  goprotocol.Option(mgl32.Vec3{4, 5, 6}),
	}
	result = p.ConvertFromLatest(actorEvent, nil)
	if _, ok := result[0].(*ActorEvent); !ok {
		t.Fatalf("ActorEvent: expected *ActorEvent, got %T", result[0])
	}

	levelSound := &packet.LevelSoundEvent{
		SoundType:      1,
		Position:       mgl32.Vec3{1, 2, 3},
		ExtraData:      2,
		EntityType:     "minecraft:pig",
		EntityUniqueID: 3,
		FireAtPosition: goprotocol.Option(mgl32.Vec3{7, 8, 9}),
	}
	result = p.ConvertFromLatest(levelSound, nil)
	if _, ok := result[0].(*LevelSoundEvent); !ok {
		t.Fatalf("LevelSoundEvent: expected *LevelSoundEvent, got %T", result[0])
	}

	locks := &packet.UpdateClientInputLocks{Locks: 3}
	result = p.ConvertFromLatest(locks, nil)
	p924Locks, ok := result[0].(*UpdateClientInputLocks)
	if !ok {
		t.Fatalf("UpdateClientInputLocks: expected wrapper, got %T", result[0])
	}
	if p924Locks.Locks != 3 {
		t.Fatalf("expected locks 3, got %d", p924Locks.Locks)
	}
}
