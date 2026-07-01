package session

import (
	"fmt"
	"reflect"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

func packetTraceSummary(pk packet.Packet) string {
	label := packetLabel(pk)
	detail := packetTraceDetail(pk)
	if detail == "" {
		return label
	}
	return label + " " + detail
}

func packetShouldLogDetail(pk packet.Packet) bool {
	switch pk.(type) {
	case *packet.UpdateAbilities,
		*packet.UpdateAdventureSettings,
		*packet.CreativeContent,
		*packet.CraftingData,
		*packet.AvailableCommands,
		*packet.InventoryContent,
		*packet.InventorySlot,
		*packet.MobEquipment,
		*packet.NetworkChunkPublisherUpdate,
		*packet.BiomeDefinitionList,
		*packet.AvailableActorIdentifiers,
		*packet.MovePlayer:
		return true
	default:
		_, _, ok := extractActorDataFields(pk)
		return ok
	}
}

func packetTraceDetail(pk packet.Packet) string {
	switch pkt := pk.(type) {
	case *packet.UpdateAbilities:
		return fmt.Sprintf("entity=%d playerPerm=%d commandPerm=%d layers=%d",
			pkt.AbilityData.EntityUniqueID,
			pkt.AbilityData.PlayerPermissions,
			pkt.AbilityData.CommandPermissions,
			len(pkt.AbilityData.Layers),
		)
	case *packet.UpdateAdventureSettings:
		return fmt.Sprintf(
			"flags=noPvM=%t noMvP=%t immutable=%t showNameTags=%t autoJump=%t",
			pkt.NoPvM, pkt.NoMvP, pkt.ImmutableWorld, pkt.ShowNameTags, pkt.AutoJump,
		)
	case *packet.CreativeContent:
		return fmt.Sprintf("groups=%d items=%d", len(pkt.Groups), len(pkt.Items))
	case *packet.CraftingData:
		return fmt.Sprintf(
			"recipes=%d potion=%d container=%d reducers=%d clear=%t",
			len(pkt.Recipes),
			len(pkt.PotionRecipes),
			len(pkt.PotionContainerChangeRecipes),
			len(pkt.MaterialReducers),
			pkt.ClearRecipes,
		)
	case *packet.AvailableCommands:
		return fmt.Sprintf(
			"enums=%d chained=%d suffixes=%d commands=%d dynamic=%d constraints=%d",
			len(pkt.Enums),
			len(pkt.ChainedSubcommands),
			len(pkt.Suffixes),
			len(pkt.Commands),
			len(pkt.DynamicEnums),
			len(pkt.Constraints),
		)
	case *packet.InventoryContent:
		return fmt.Sprintf(
			"window=%d slots=%d container=%s storage=%s",
			pkt.WindowID,
			len(pkt.Content),
			formatFullContainerName(pkt.Container),
			formatItemInstance(pkt.StorageItem),
		)
	case *packet.InventorySlot:
		return fmt.Sprintf(
			"window=%d slot=%d container=%s storage=%s item=%s",
			pkt.WindowID,
			pkt.Slot,
			formatOptionalFullContainerName(pkt.Container),
			formatOptionalItemInstance(pkt.StorageItem),
			formatItemInstance(pkt.NewItem),
		)
	case *packet.MobEquipment:
		return fmt.Sprintf(
			"runtime=%d slot=%d hotbar=%d window=%d item=%s",
			pkt.EntityRuntimeID,
			pkt.InventorySlot,
			pkt.HotBarSlot,
			pkt.WindowID,
			formatItemInstance(pkt.NewItem),
		)
	case *packet.NetworkChunkPublisherUpdate:
		return fmt.Sprintf(
			"pos=%s radius=%d saved=%d",
			formatBlockPos(pkt.Position),
			pkt.Radius,
			len(pkt.SavedChunks),
		)
	case *packet.BiomeDefinitionList:
		return fmt.Sprintf("biomes=%d strings=%d", len(pkt.BiomeDefinitions), len(pkt.StringList))
	case *packet.AvailableActorIdentifiers:
		return fmt.Sprintf("bytes=%d", len(pkt.SerialisedEntityIdentifiers))
	case *packet.SetActorData:
		return fmt.Sprintf(
			"runtime=%d metadata=%d [%s]",
			pkt.EntityRuntimeID,
			len(pkt.EntityMetadata),
			formatActorMetadataSummary(pkt.EntityMetadata),
		)
	case *packet.MovePlayer:
		return fmt.Sprintf(
			"runtime=%d mode=%d pos=%s pitch=%.2f yaw=%.2f onGround=%t",
			pkt.EntityRuntimeID,
			pkt.Mode,
			formatVec3(pkt.Position),
			pkt.Pitch,
			pkt.Yaw,
			pkt.OnGround,
		)
	case *packet.PlayerAuthInput:
		return fmt.Sprintf(
			"tick=%d pos=%s move=%s raw=%s inputMode=%d playMode=%d interaction=%d flags=%s",
			pkt.Tick,
			formatVec3(pkt.Position),
			formatVec2(pkt.MoveVector),
			formatVec2(pkt.RawMoveVector),
			pkt.InputMode,
			pkt.PlayMode,
			pkt.InteractionModel,
			formatPlayerAuthInputFlags(pkt.InputData),
		)
	case *packet.LevelChunk:
		return fmt.Sprintf(
			"pos=%s dim=%d subchunks=%d cache=%t blobs=%d raw=%d rawHead=%s",
			formatChunkPos(pkt.Position),
			pkt.Dimension,
			pkt.SubChunkCount,
			pkt.CacheEnabled,
			len(pkt.BlobHashes),
			len(pkt.RawPayload),
			formatByteHead(pkt.RawPayload, 16),
		)
	case *packet.StartGame:
		return fmt.Sprintf(
			"runtime=%d unique=%d mode=%d pos=%s dim=%d chunkTickRadius=%d rules=%d experiments=%d movement=(rewind=%d blockBreaking=%t) authInv=%t clientSideGen=%t blockHashes=%t authSound=%t",
			pkt.EntityRuntimeID,
			pkt.EntityUniqueID,
			pkt.PlayerGameMode,
			formatVec3(pkt.PlayerPosition),
			pkt.Dimension,
			pkt.ServerChunkTickRadius,
			len(pkt.GameRules),
			len(pkt.Experiments),
			pkt.PlayerMovementSettings.RewindHistorySize,
			pkt.PlayerMovementSettings.ServerAuthoritativeBlockBreaking,
			pkt.ServerAuthoritativeInventory,
			pkt.ClientSideGeneration,
			pkt.UseBlockNetworkIDHashes,
			pkt.ServerAuthoritativeSound,
		)
	default:
		if runtimeID, meta, ok := extractActorDataFields(pk); ok {
			return fmt.Sprintf(
				"runtime=%d metadata=%d [%s]",
				runtimeID,
				len(meta),
				formatActorMetadataSummary(meta),
			)
		}
		return ""
	}
}

func formatFullContainerName(v protocol.FullContainerName) string {
	return fmt.Sprintf("container=%d dynamic=%s", v.ContainerID, formatOptionalUint32(v.DynamicContainerID))
}

func formatOptionalFullContainerName(v protocol.Optional[protocol.FullContainerName]) string {
	value, ok := v.Value()
	if !ok {
		return "unset"
	}
	return formatFullContainerName(value)
}

func formatItemInstance(v protocol.ItemInstance) string {
	if v.StackNetworkID == 0 && v.Stack.NetworkID == 0 && v.Stack.Count == 0 && len(v.Stack.NBTData) == 0 {
		return "empty"
	}
	return fmt.Sprintf(
		"stackNet=%d type=%d:%d count=%d nbt=%d",
		v.StackNetworkID,
		v.Stack.NetworkID,
		v.Stack.MetadataValue,
		v.Stack.Count,
		len(v.Stack.NBTData),
	)
}

func formatOptionalItemInstance(v protocol.Optional[protocol.ItemInstance]) string {
	value, ok := v.Value()
	if !ok {
		return "unset"
	}
	return formatItemInstance(value)
}

func formatOptionalUint32(v protocol.Optional[uint32]) string {
	value, ok := v.Value()
	if !ok {
		return "unset"
	}
	return fmt.Sprintf("%d", value)
}

func formatBlockPos(pos protocol.BlockPos) string {
	return fmt.Sprintf("(%d,%d,%d)", pos.X(), pos.Y(), pos.Z())
}

func formatVec2(pos mgl32.Vec2) string {
	return fmt.Sprintf("(%.2f,%.2f)", pos[0], pos[1])
}

func formatChunkPos(pos protocol.ChunkPos) string {
	return fmt.Sprintf("(%d,%d)", pos.X(), pos.Z())
}

func formatVec3(pos mgl32.Vec3) string {
	return fmt.Sprintf("(%.2f,%.2f,%.2f)", pos[0], pos[1], pos[2])
}

func formatByteHead(data []byte, limit int) string {
	if len(data) == 0 {
		return "empty"
	}
	if limit > len(data) {
		limit = len(data)
	}
	return fmt.Sprintf("%x", data[:limit])
}

func formatPlayerAuthInputFlags(bits protocol.Bitset) string {
	type flag struct {
		index int
		name  string
	}

	flags := []flag{
		{packet.InputFlagJumping, "jumping"},
		{packet.InputFlagSprinting, "sprinting"},
		{packet.InputFlagHandledTeleport, "handledTeleport"},
		{packet.InputFlagClientPredictedVehicle, "clientPredictedVehicle"},
		{packet.InputFlagPerformItemInteraction, "itemInteraction"},
		{packet.InputFlagPerformItemStackRequest, "stackRequest"},
		{packet.InputFlagPerformBlockActions, "blockActions"},
		{packet.InputFlagStartFlying, "startFlying"},
		{packet.InputFlagStopFlying, "stopFlying"},
		{packet.InputFlagStartSwimming, "startSwimming"},
		{packet.InputFlagStartGliding, "startGliding"},
		{packet.InputFlagStopGliding, "stopGliding"},
		{packet.InputFlagStartCrawling, "startCrawling"},
		{packet.InputFlagStopCrawling, "stopCrawling"},
		{packet.InputFlagStartSpinAttack, "startSpinAttack"},
		{packet.InputFlagStopSpinAttack, "stopSpinAttack"},
	}

	parts := make([]string, 0, len(flags))
	for _, flag := range flags {
		if bitsetHasFlag(bits, flag.index) {
			parts = append(parts, flag.name)
		}
	}
	if len(parts) == 0 {
		return "none"
	}
	return stringsJoin(parts, ",")
}

func bitsetHasFlag(bits protocol.Bitset, index int) (ok bool) {
	defer func() {
		if recover() != nil {
			ok = false
		}
	}()
	return bits.Load(index)
}

func formatActorMetadataSummary(metadata map[uint32]any) string {
	if len(metadata) == 0 {
		return "empty"
	}

	keys := make([]uint32, 0, len(metadata))
	for key := range metadata {
		keys = append(keys, key)
	}
	sortUint32s(keys)

	parts := make([]string, 0, len(keys))
	for _, key := range keys {
		value := metadata[key]
		parts = append(parts, fmt.Sprintf("%d:%T=%s", key, value, summarizeDebugValue(value)))
	}
	return stringsJoin(parts, ", ")
}

func summarizeDebugValue(v any) string {
	if v == nil {
		return "nil"
	}

	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Bool:
		return fmt.Sprintf("%t", rv.Bool())
	case reflect.String:
		return fmt.Sprintf("%q", rv.String())
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return fmt.Sprintf("%d", rv.Int())
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return fmt.Sprintf("%d", rv.Uint())
	case reflect.Float32, reflect.Float64:
		return fmt.Sprintf("%g", rv.Float())
	case reflect.Slice, reflect.Array, reflect.Map:
		return fmt.Sprintf("len=%d", rv.Len())
	case reflect.Ptr:
		if rv.IsNil() {
			return "nil"
		}
		return rv.Type().String()
	case reflect.Struct:
		return rv.Type().String()
	default:
		return fmt.Sprintf("%v", v)
	}
}

func sortUint32s(values []uint32) {
	for i := 1; i < len(values); i++ {
		for j := i; j > 0 && values[j] < values[j-1]; j-- {
			values[j], values[j-1] = values[j-1], values[j]
		}
	}
}

func stringsJoin(values []string, sep string) string {
	switch len(values) {
	case 0:
		return ""
	case 1:
		return values[0]
	}

	total := len(sep) * (len(values) - 1)
	for _, value := range values {
		total += len(value)
	}

	buf := make([]byte, 0, total)
	for i, value := range values {
		if i > 0 {
			buf = append(buf, sep...)
		}
		buf = append(buf, value...)
	}
	return string(buf)
}
