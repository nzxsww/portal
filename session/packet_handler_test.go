package session

import (
	"testing"

	portalprotocol "github.com/paroxity/portal/protocol"
	"github.com/sandertv/gophertunnel/minecraft"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

type discardLogger struct{}

func (discardLogger) Debugf(string, ...interface{}) {}
func (discardLogger) Infof(string, ...interface{})  {}
func (discardLogger) Errorf(string, ...interface{}) {}
func (discardLogger) Fatalf(string, ...interface{}) {}

func TestTranslateToBackendKeepsSessionTranslationSinglePass(t *testing.T) {
	translator := portalprotocol.NewSessionTranslator(minecraft.GameData{
		EntityRuntimeID: 1,
		EntityUniqueID:  11,
	})
	translator.UpdateGameData(minecraft.GameData{
		EntityRuntimeID: 2,
		EntityUniqueID:  22,
	})

	s := &Session{
		SessionTranslator: translator,
		log:               discardLogger{},
	}

	pk := &packet.MovePlayer{
		EntityRuntimeID: 1,
	}

	s.SessionTranslator.TranslatePacket(pk)
	if pk.EntityRuntimeID != 2 {
		t.Fatalf("expected pre-translation to rewrite runtime ID to 2, got %d", pk.EntityRuntimeID)
	}

	out := s.translateToBackend(pk)
	if len(out) != 1 {
		t.Fatalf("expected exactly one backend packet, got %d", len(out))
	}

	moved, ok := out[0].(*packet.MovePlayer)
	if !ok {
		t.Fatalf("expected *packet.MovePlayer, got %T", out[0])
	}
	if moved.EntityRuntimeID != 2 {
		t.Fatalf("expected backend packet to keep translated runtime ID 2, got %d", moved.EntityRuntimeID)
	}
}
