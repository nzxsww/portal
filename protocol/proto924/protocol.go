package proto924

import (
	"fmt"
	"io"
	"os"
	"sync"

	"github.com/paroxity/portal/protocol/blockpalette"
	"github.com/paroxity/portal/protocol/chunk924"
	"github.com/paroxity/portal/protocol/convert"
	"github.com/sandertv/gophertunnel/minecraft"
	goprotocol "github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

// ExcludedPackets lists packet IDs that were introduced after protocol 924
// and should be dropped when converting to 924 format.
var ExcludedPackets = []uint32{
	packet.IDClientBoundDataStore,
	packet.IDServerBoundDataStore,
	packet.IDResourcePacksReadyForValidation,
	packet.IDLocatorBar,
	packet.IDPartyChanged,
	packet.IDServerBoundDataDrivenScreenClosed,
	packet.IDSyncWorldClocks,
	packet.IDClientBoundAttributeLayerSync,
	packet.IDServerStoreInfo,
	packet.IDServerPresenceInfo,
	packet.IDJigsawStructureData,
	packet.IDTrimData,
	packet.IDVoxelShapes,
}

// Protocol implements minecraft.Protocol for Minecraft 1.26.2 (protocol 924).
// It chains to Next (the next newer protocol) for base pools and conversion so
// that each protocol only needs to handle its own differences from the immediately
// newer version. Set Next to the next newer protocol (e.g., proto975.Protocol{}).
type Protocol struct {
	// DebugConvert enables verbose logging of every packet conversion to stderr.
	// In production, leave this false.
	DebugConvert bool

	// DebugWriter is the io.Writer for debug output. Defaults to os.Stderr when DebugConvert is true.
	DebugWriter io.Writer
}

func (p Protocol) ID() int32   { return 924 }
func (p Protocol) Ver() string { return "1.26.2" }

// debugWriter returns the writer for debug logs, defaulting to os.Stderr.
func (p Protocol) debugWriter() io.Writer {
	if p.DebugWriter != nil {
		return p.DebugWriter
	}
	return os.Stderr
}

// debugf logs a formatted debug message if DebugConvert is enabled.
func (p Protocol) debugf(format string, args ...interface{}) {
	if p.DebugConvert {
		fmt.Fprintf(p.debugWriter(), format+"\n", args...)
	}
}

// Packets builds on the next protocol's pool, removing packets added after 924.
func (p Protocol) Packets(listener bool) packet.Pool {
	var pool packet.Pool
	if listener {
		pool = packet.NewClientPool()
	} else {
		pool = packet.NewServerPool()
	}
	for _, id := range ExcludedPackets {
		delete(pool, id)
	}
	if _, ok := pool[packet.IDPlayerEnchantOptions]; ok {
		pool[packet.IDPlayerEnchantOptions] = func() packet.Packet {
			return &PlayerEnchantOptions{}
		}
	}
	if _, ok := pool[packet.IDSetActorData]; ok {
		pool[packet.IDSetActorData] = func() packet.Packet {
			return &SetActorData{}
		}
	}
	if _, ok := pool[packet.IDStartGame]; ok {
		pool[packet.IDStartGame] = func() packet.Packet {
			return &StartGame{}
		}
	}
	if _, ok := pool[packet.IDInventorySlot]; ok {
		pool[packet.IDInventorySlot] = func() packet.Packet {
			return &InventorySlot{}
		}
	}
	return pool
}

func (Protocol) NewReader(r minecraft.ByteReader, shieldID int32, enableLimits bool) goprotocol.IO {
	return newReader(goprotocol.NewReader(r, shieldID, enableLimits))
}

func (Protocol) NewWriter(w minecraft.ByteWriter, shieldID int32) goprotocol.IO {
	return newWriter(goprotocol.NewWriter(w, shieldID))
}

// Downgrade converts a packet from the next newer supported version to 924.
func (p Protocol) Downgrade(pk packet.Packet, conn *minecraft.Conn) []packet.Packet {
	// Check for packets that don't exist in 924 — drop them silently.
	if convert.HasAnyID(pk, ExcludedPackets...) {
		p.debugf("[proto924→] DROPPED: %T (ID=%d)", pk, pk.ID())
		return nil
	}

	switch pkt := pk.(type) {
	case *packet.StartGame:
		converted := downgradeStartGame(pkt, conn)
		p.debugf("[proto924→] StartGame: GameVersion=%q, EntRuntimeID=%d, Blocks=%d, ChunkRadius=%d, PlayerPerm=%d, Movement=(rewind=%d blockBreaking=%t), AuthInv=%t, ClientSideGen=%t, BlockHashes=%t, AuthSound=%t, BaseGameVersion=%q",
			converted.GameVersion,
			converted.EntityRuntimeID,
			len(converted.Blocks),
			converted.ServerChunkTickRadius,
			converted.PlayerPermissions,
			converted.PlayerMovementSettings.RewindHistorySize,
			converted.PlayerMovementSettings.ServerAuthoritativeBlockBreaking,
			converted.ServerAuthoritativeInventory,
			converted.ClientSideGeneration,
			converted.UseBlockNetworkIDHashes,
			converted.ServerAuthoritativeSound,
			converted.BaseGameVersion,
		)
		return []packet.Packet{converted}

	case *packet.PlayerEnchantOptions:
		// Convert Cost from uint8 (975) to uint32 (924) per-enchant-option.
		p.debugf("[proto924→] PlayerEnchantOptions: %d options", len(pkt.Options))
		result := &PlayerEnchantOptions{
			Options: make([]EnchantOption, len(pkt.Options)),
		}
		for i, opt := range pkt.Options {
			result.Options[i].Cost = uint32(opt.Cost)
			result.Options[i].Enchantments = opt.Enchantments
			result.Options[i].Name = opt.Name
			result.Options[i].RecipeNetworkID = opt.RecipeNetworkID
		}
		return []packet.Packet{result}

	case *packet.SetActorData:
		p.debugf("[proto924→] SetActorData: runtime=%d metadata=%d properties=(ints:%d,floats:%d) tick=%d",
			pkt.EntityRuntimeID, len(pkt.EntityMetadata), len(pkt.EntityProperties.IntegerProperties), len(pkt.EntityProperties.FloatProperties), pkt.Tick)
		meta := make(goprotocol.EntityMetadata, len(pkt.EntityMetadata))
		for k, v := range pkt.EntityMetadata {
			if k == 38 || k == 81 || k == 87 || k == 88 {
				// Index 38 (usually bounding box/custom scale/agent IDs) and others added in later versions cause crashes on 924
				continue
			}
			meta[k] = v
		}
		return []packet.Packet{&SetActorData{
			EntityRuntimeID: pkt.EntityRuntimeID,
			EntityMetadata:  meta,
		}}

	case *packet.InventorySlot:
		return []packet.Packet{downgradeInventorySlot(pkt)}

	case *packet.PlaySound:
		return []packet.Packet{downgradePlaySound(pkt)}

	case *packet.ActorEvent:
		return []packet.Packet{downgradeActorEvent(pkt)}

	case *packet.LevelSoundEvent:
		return []packet.Packet{downgradeLevelSoundEvent(pkt)}

	case *packet.UpdateClientInputLocks:
		return []packet.Packet{downgradeUpdateClientInputLocks(pkt)}

	case *packet.AddPlayer:
		p.debugf("[proto924→] AddPlayer: runtime=%d username=%q", pkt.EntityRuntimeID, pkt.Username)
		// Strip EntityProperties (not in 924) — make a copy to avoid mutating the original
		cp := *pkt
		cp.EntityProperties = goprotocol.EntityProperties{}
		return []packet.Packet{&cp}

	case *packet.AddActor:
		p.debugf("[proto924→] AddActor: runtime=%d type=%q", pkt.EntityRuntimeID, pkt.EntityType)
		cp := *pkt
		cp.EntityProperties = goprotocol.EntityProperties{}
		return []packet.Packet{&cp}

	case *packet.AddItemActor:
		p.debugf("[proto924→] AddItemActor: runtime=%d", pkt.EntityRuntimeID)
		return []packet.Packet{pkt}

	case *packet.LevelChunk:
		downgrader, err := chunkDowngrader()
		if err != nil {
			p.debugf("[proto924→] LevelChunk: PASS (translator unavailable: %v)", err)
			return []packet.Packet{pk}
		}
		newPayload, err := downgrader.Downgrade(pkt.RawPayload, pkt.SubChunkCount)
		if err != nil {
			p.debugf("[proto924→] LevelChunk: PASS (translate failed pos=(%d,%d): %v)", pkt.Position[0], pkt.Position[1], err)
			return []packet.Packet{pk}
		}
		cp := *pkt
		cp.RawPayload = newPayload
		p.debugf("[proto924→] LevelChunk: pos=(%d,%d) subchunks=%d rawIn=%d rawOut=%d", pkt.Position[0], pkt.Position[1], pkt.SubChunkCount, len(pkt.RawPayload), len(newPayload))
		return []packet.Packet{&cp}

	default:
		p.debugf("[proto924→] PASS: %T (ID=%d)", pk, pk.ID())
		return []packet.Packet{pk}
	}
}

// Upgrade converts a packet from 924 to the next newer supported version.
func (p Protocol) Upgrade(pk packet.Packet, conn *minecraft.Conn) []packet.Packet {
	switch pkt := pk.(type) {
	case *PlayerEnchantOptions:
		// Convert Cost from uint32 (924) to uint8 (975) per-enchant-option.
		p.debugf("[proto924←] PlayerEnchantOptions: %d options", len(pkt.Options))
		result := &packet.PlayerEnchantOptions{
			Options: make([]goprotocol.EnchantmentOption, len(pkt.Options)),
		}
		for i, opt := range pkt.Options {
			result.Options[i].Cost = uint8(opt.Cost)
			result.Options[i].Enchantments = opt.Enchantments
			result.Options[i].Name = opt.Name
			result.Options[i].RecipeNetworkID = opt.RecipeNetworkID
		}
		pk = result
	case *SetActorData:
		pk = &packet.SetActorData{
			EntityRuntimeID: pkt.EntityRuntimeID,
			EntityMetadata:  pkt.EntityMetadata,
		}
	case *InventorySlot:
		pk = upgradeInventorySlot(pkt)
	case *StartGame:
		pk = upgradeStartGame(pkt)
	default:
		p.debugf("[proto924←] PASS: %T (ID=%d)", pk, pk.ID())
	}
	return []packet.Packet{pk}
}

// ConvertFromLatest preserves compatibility with minecraft.Protocol and represents a one-step downgrade.
func (p Protocol) ConvertFromLatest(pk packet.Packet, conn *minecraft.Conn) []packet.Packet {
	return p.Downgrade(pk, conn)
}

// ConvertToLatest preserves compatibility with minecraft.Protocol and represents a one-step upgrade.
func (p Protocol) ConvertToLatest(pk packet.Packet, conn *minecraft.Conn) []packet.Packet {
	return p.Upgrade(pk, conn)
}

// Compile-time interface checks.
var _ minecraft.Protocol = Protocol{}

// chunkDowngrader lazily builds the shared LevelChunk translator on first use.
// It is safe for concurrent access.
var (
	chunkDowngraderOnce sync.Once
	chunkDowngraderVal  *chunk924.Downgrader
	chunkDowngraderErr  error
)

func chunkDowngrader() (*chunk924.Downgrader, error) {
	chunkDowngraderOnce.Do(func() {
		src, err := blockpalette.ForProtocol(blockpalette.Protocol975)
		if err != nil {
			chunkDowngraderErr = fmt.Errorf("load 975 palette: %w", err)
			return
		}
		dst, err := blockpalette.ForProtocol(blockpalette.Protocol924)
		if err != nil {
			chunkDowngraderErr = fmt.Errorf("load 924 palette: %w", err)
			return
		}
		tr, err := blockpalette.NewTranslator(src, dst, "minecraft:info_update", nil)
		if err != nil {
			chunkDowngraderErr = fmt.Errorf("build translator: %w", err)
			return
		}
		chunkDowngraderVal = chunk924.New(tr)
	})
	return chunkDowngraderVal, chunkDowngraderErr
}
