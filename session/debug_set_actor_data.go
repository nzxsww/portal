package session

import (
	"reflect"

	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

func (s *Session) trackEntityTypes(pk packet.Packet) {
	switch p := pk.(type) {
	case *packet.AddActor:
		s.entityTypes[p.EntityRuntimeID] = p.EntityType
	case *packet.AddPlayer:
		s.entityTypes[p.EntityRuntimeID] = "player:" + p.Username
	case *packet.AddItemActor:
		s.entityTypes[p.EntityRuntimeID] = "item"
	}
}

func (s *Session) debugClientBoundPacket(pk packet.Packet) {
	if s.bridge == nil || s.bridge.ClientID().Int32() != 924 {
		return
	}

	if !packetShouldLogDetail(pk) {
		return
	}

	if runtimeID, meta, ok := extractActorDataFields(pk); ok {
		entityName := s.entityTypes[runtimeID]
		if entityName != "" {
			entityName = " entity=" + entityName
		}

		s.log.Debugf(
			"[S→C][924] %T runtime=%d%s metadata=%d [%s]",
			pk, runtimeID, entityName, len(meta),
			formatActorMetadataSummary(meta),
		)
		return
	}

	detail := packetTraceDetail(pk)
	if detail == "" {
		return
	}

	s.log.Debugf("[S→C][924] %T %s", pk, detail)
}

// extractActorDataFields extracts EntityRuntimeID and EntityMetadata from any
// struct that has those fields (e.g. *packet.SetActorData, *proto924.SetActorData).
// Uses reflection to safely handle named map types like goprotocol.EntityMetadata.
func extractActorDataFields(pk any) (uint64, map[uint32]any, bool) {
	v := reflect.ValueOf(pk)
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}
	if v.Kind() != reflect.Struct {
		return 0, nil, false
	}
	runtimeField := v.FieldByName("EntityRuntimeID")
	metaField := v.FieldByName("EntityMetadata")
	if !runtimeField.IsValid() || !metaField.IsValid() {
		return 0, nil, false
	}
	runtimeID, runtimeOk := runtimeField.Interface().(uint64)
	if !runtimeOk {
		return 0, nil, false
	}
	metadata := make(map[uint32]any, metaField.Len())
	for _, key := range metaField.MapKeys() {
		k, ok := key.Interface().(uint32)
		if !ok {
			continue
		}
		metadata[k] = metaField.MapIndex(key).Interface()
	}
	return runtimeID, metadata, true
}
