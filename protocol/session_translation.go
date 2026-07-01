package protocol

import (
	"github.com/sandertv/gophertunnel/minecraft"
	goprotocol "github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
	"go.uber.org/atomic"
)

// SessionTranslator carries the state needed to keep entity identities stable
// while a player connects, plays, and transfers between backend servers.
type SessionTranslator struct {
	originalRuntimeID uint64
	originalUniqueID  int64

	currentRuntimeID atomic.Uint64
	currentUniqueID  atomic.Int64
}

// NewSessionTranslator creates a translator from the initial game data.
func NewSessionTranslator(data minecraft.GameData) *SessionTranslator {
	return &SessionTranslator{
		originalRuntimeID: data.EntityRuntimeID,
		originalUniqueID:  data.EntityUniqueID,
		currentRuntimeID:  *atomic.NewUint64(data.EntityRuntimeID),
		currentUniqueID:   *atomic.NewInt64(data.EntityUniqueID),
	}
}

// UpdateGameData updates the translator with the runtime IDs from a new server.
func (t *SessionTranslator) UpdateGameData(data minecraft.GameData) {
	t.currentRuntimeID.Store(data.EntityRuntimeID)
	t.currentUniqueID.Store(data.EntityUniqueID)
}

// OriginalRuntimeID returns the player's original runtime ID from the first backend.
func (t *SessionTranslator) OriginalRuntimeID() uint64 {
	return t.originalRuntimeID
}

// OriginalUniqueID returns the player's original unique ID from the first backend.
func (t *SessionTranslator) OriginalUniqueID() int64 {
	return t.originalUniqueID
}

// TranslatePacket rewrites runtime IDs and entity metadata so the client keeps
// seeing a stable self-reference across version and server boundaries.
func (t *SessionTranslator) TranslatePacket(pk packet.Packet) {
	switch pk := pk.(type) {
	case *packet.ActorEvent:
		pk.EntityRuntimeID = t.translateRuntimeID(pk.EntityRuntimeID)
	case *packet.ActorPickRequest:
		pk.EntityUniqueID = t.translateUniqueID(pk.EntityUniqueID)
	case *packet.AddActor:
		pk.EntityUniqueID = t.translateUniqueID(pk.EntityUniqueID)
		pk.EntityRuntimeID = t.translateRuntimeID(pk.EntityRuntimeID)
		pk.EntityMetadata = t.translateEntityMetadata(pk.EntityMetadata)
		for i := range pk.EntityLinks {
			pk.EntityLinks[i] = t.translateEntityLink(pk.EntityLinks[i])
		}
	case *packet.AgentAnimation:
		pk.EntityRuntimeID = t.translateRuntimeID(pk.EntityRuntimeID)
	case *packet.AddItemActor:
		pk.EntityUniqueID = t.translateUniqueID(pk.EntityUniqueID)
		pk.EntityRuntimeID = t.translateRuntimeID(pk.EntityRuntimeID)
		pk.EntityMetadata = t.translateEntityMetadata(pk.EntityMetadata)
	case *packet.AddPainting:
		pk.EntityUniqueID = t.translateUniqueID(pk.EntityUniqueID)
		pk.EntityRuntimeID = t.translateRuntimeID(pk.EntityRuntimeID)
	case *packet.AddPlayer:
		pk.AbilityData.EntityUniqueID = t.translateUniqueID(pk.AbilityData.EntityUniqueID)
		pk.EntityRuntimeID = t.translateRuntimeID(pk.EntityRuntimeID)
		pk.EntityMetadata = t.translateEntityMetadata(pk.EntityMetadata)
		for i := range pk.EntityLinks {
			pk.EntityLinks[i] = t.translateEntityLink(pk.EntityLinks[i])
		}
		pk.AbilityData.EntityUniqueID = t.translateUniqueID(pk.AbilityData.EntityUniqueID)
	case *packet.AddVolumeEntity:
		pk.EntityRuntimeID = uint32(t.translateRuntimeID(uint64(pk.EntityRuntimeID)))
	case *packet.AdventureSettings:
		pk.PlayerUniqueID = t.translateUniqueID(pk.PlayerUniqueID)
	case *packet.Animate:
		pk.EntityRuntimeID = t.translateRuntimeID(pk.EntityRuntimeID)
	case *packet.AnimateEntity:
		for i := range pk.EntityRuntimeIDs {
			pk.EntityRuntimeIDs[i] = t.translateRuntimeID(pk.EntityRuntimeIDs[i])
		}
	case *packet.BossEvent:
		pk.BossEntityUniqueID = t.translateUniqueID(pk.BossEntityUniqueID)
		pk.PlayerUniqueID = t.translateUniqueID(pk.PlayerUniqueID)
	case *packet.Camera:
		pk.CameraEntityUniqueID = t.translateUniqueID(pk.CameraEntityUniqueID)
		pk.TargetPlayerUniqueID = t.translateUniqueID(pk.TargetPlayerUniqueID)
	case *packet.ChangeMobProperty:
		pk.EntityUniqueID = t.translateUniqueID(pk.EntityUniqueID)
	case *packet.ClientBoundMapItemData:
		for i, x := range pk.TrackedObjects {
			if x.Type == goprotocol.MapObjectTypeEntity {
				x.EntityUniqueID = t.translateUniqueID(x.EntityUniqueID)
				pk.TrackedObjects[i] = x
			}
		}
	case *packet.ClientCheatAbility:
		pk.AbilityData.EntityUniqueID = t.translateUniqueID(pk.AbilityData.EntityUniqueID)
	case *packet.CommandBlockUpdate:
		if !pk.Block {
			pk.MinecartEntityRuntimeID = t.translateRuntimeID(pk.MinecartEntityRuntimeID)
		}
	case *packet.CommandOutput:
		pk.CommandOrigin.PlayerUniqueID = t.translateUniqueID(pk.CommandOrigin.PlayerUniqueID)
	case *packet.CommandRequest:
		pk.CommandOrigin.PlayerUniqueID = t.translateUniqueID(pk.CommandOrigin.PlayerUniqueID)
	case *packet.ContainerOpen:
		pk.ContainerEntityUniqueID = t.translateUniqueID(pk.ContainerEntityUniqueID)
	case *packet.CreatePhoto:
		pk.EntityUniqueID = t.translateUniqueID(pk.EntityUniqueID)
	case *packet.DebugInfo:
		pk.PlayerUniqueID = t.translateUniqueID(pk.PlayerUniqueID)
	case *packet.Emote:
		pk.EntityRuntimeID = t.translateRuntimeID(pk.EntityRuntimeID)
	case *packet.EmoteList:
		pk.PlayerRuntimeID = t.translateRuntimeID(pk.PlayerRuntimeID)
	case *packet.Event:
		pk.EntityRuntimeID = int64(t.translateRuntimeID(uint64(pk.EntityRuntimeID)))
		switch data := pk.Event.(type) {
		case *goprotocol.MobKilledEvent:
			data.KillerEntityUniqueID = t.translateUniqueID(data.KillerEntityUniqueID)
			data.VictimEntityUniqueID = t.translateUniqueID(data.VictimEntityUniqueID)
		case *goprotocol.BossKilledEvent:
			data.BossEntityUniqueID = t.translateUniqueID(data.BossEntityUniqueID)
		case *goprotocol.PetDiedEvent:
		}
	case *packet.Interact:
		pk.TargetEntityRuntimeID = t.translateRuntimeID(pk.TargetEntityRuntimeID)
	case *packet.InventoryTransaction:
		switch data := pk.TransactionData.(type) {
		case *goprotocol.UseItemOnEntityTransactionData:
			data.TargetEntityRuntimeID = t.translateRuntimeID(data.TargetEntityRuntimeID)
		}
	case *packet.MobArmourEquipment:
		pk.EntityRuntimeID = t.translateRuntimeID(pk.EntityRuntimeID)
	case *packet.MobEffect:
		pk.EntityRuntimeID = t.translateRuntimeID(pk.EntityRuntimeID)
	case *packet.MobEquipment:
		pk.EntityRuntimeID = t.translateRuntimeID(pk.EntityRuntimeID)
	case *packet.MotionPredictionHints:
		pk.EntityRuntimeID = t.translateRuntimeID(pk.EntityRuntimeID)
	case *packet.MoveActorAbsolute:
		pk.EntityRuntimeID = t.translateRuntimeID(pk.EntityRuntimeID)
	case *packet.MoveActorDelta:
		pk.EntityRuntimeID = t.translateRuntimeID(pk.EntityRuntimeID)
	case *packet.MovePlayer:
		pk.EntityRuntimeID = t.translateRuntimeID(pk.EntityRuntimeID)
		pk.RiddenEntityRuntimeID = t.translateRuntimeID(pk.RiddenEntityRuntimeID)
	case *packet.NPCDialogue:
		pk.EntityUniqueID = uint64(t.translateUniqueID(int64(pk.EntityUniqueID)))
	case *packet.NPCRequest:
		pk.EntityRuntimeID = t.translateRuntimeID(pk.EntityRuntimeID)
	case *packet.PhotoTransfer:
		pk.OwnerEntityUniqueID = t.translateUniqueID(pk.OwnerEntityUniqueID)
	case *packet.PlayerAction:
		pk.EntityRuntimeID = t.translateRuntimeID(pk.EntityRuntimeID)
	case *packet.PlayerAuthInput:
		if pk.InputData.Load(packet.InputFlagClientPredictedVehicle) {
			pk.ClientPredictedVehicle = t.translateUniqueID(pk.ClientPredictedVehicle)
		}
	case *packet.PlayerList:
		for i := range pk.Entries {
			pk.Entries[i].EntityUniqueID = t.translateUniqueID(pk.Entries[i].EntityUniqueID)
		}
	case *packet.RemoveActor:
		pk.EntityUniqueID = t.translateUniqueID(pk.EntityUniqueID)
	case *packet.RemoveVolumeEntity:
		pk.EntityRuntimeID = uint32(t.translateRuntimeID(uint64(pk.EntityRuntimeID)))
	case *packet.Respawn:
		pk.EntityRuntimeID = t.translateRuntimeID(pk.EntityRuntimeID)
	case *packet.SetActorData:
		pk.EntityRuntimeID = t.translateRuntimeID(pk.EntityRuntimeID)
		pk.EntityMetadata = t.translateEntityMetadata(pk.EntityMetadata)
	case *packet.SetActorLink:
		pk.EntityLink = t.translateEntityLink(pk.EntityLink)
	case *packet.SetActorMotion:
		pk.EntityRuntimeID = t.translateRuntimeID(pk.EntityRuntimeID)
	case *packet.SetLocalPlayerAsInitialised:
		pk.EntityRuntimeID = t.translateRuntimeID(pk.EntityRuntimeID)
	case *packet.SetScore:
		for i := range pk.Entries {
			if pk.Entries[i].IdentityType != goprotocol.ScoreboardIdentityFakePlayer {
				pk.Entries[i].EntityUniqueID = t.translateUniqueID(pk.Entries[i].EntityUniqueID)
			}
		}
	case *packet.SetScoreboardIdentity:
		if pk.ActionType != packet.ScoreboardIdentityActionClear {
			for i := range pk.Entries {
				pk.Entries[i].EntityUniqueID = t.translateUniqueID(pk.Entries[i].EntityUniqueID)
			}
		}
	case *packet.ShowCredits:
		pk.PlayerRuntimeID = t.translateRuntimeID(pk.PlayerRuntimeID)
	case *packet.SpawnParticleEffect:
		pk.EntityUniqueID = t.translateUniqueID(pk.EntityUniqueID)
	case *packet.StartGame:
		pk.EntityUniqueID = t.translateUniqueID(pk.EntityUniqueID)
		pk.EntityRuntimeID = t.translateRuntimeID(pk.EntityRuntimeID)
	case *packet.StructureBlockUpdate:
		pk.Settings.LastEditingPlayerUniqueID = t.translateUniqueID(pk.Settings.LastEditingPlayerUniqueID)
	case *packet.StructureTemplateDataRequest:
		pk.Settings.LastEditingPlayerUniqueID = t.translateUniqueID(pk.Settings.LastEditingPlayerUniqueID)
	case *packet.TakeItemActor:
		pk.ItemEntityRuntimeID = t.translateRuntimeID(pk.ItemEntityRuntimeID)
		pk.TakerEntityRuntimeID = t.translateRuntimeID(pk.TakerEntityRuntimeID)
	case *packet.UpdateAbilities:
		pk.AbilityData.EntityUniqueID = t.translateUniqueID(pk.AbilityData.EntityUniqueID)
	case *packet.UpdateAttributes:
		pk.EntityRuntimeID = t.translateRuntimeID(pk.EntityRuntimeID)
	case *packet.UpdateBlockSynced:
		pk.EntityUniqueID = uint64(t.translateUniqueID(int64(pk.EntityUniqueID)))
	case *packet.UpdateEquip:
		pk.EntityUniqueID = t.translateUniqueID(pk.EntityUniqueID)
	case *packet.UpdatePlayerGameType:
		pk.PlayerUniqueID = t.translateUniqueID(pk.PlayerUniqueID)
	case *packet.UpdateSubChunkBlocks:
		for i, entry := range pk.Blocks {
			pk.Blocks[i].SyncedUpdateEntityUniqueID = uint64(t.translateUniqueID(int64(entry.SyncedUpdateEntityUniqueID)))
		}
		for i, entry := range pk.Extra {
			pk.Extra[i].SyncedUpdateEntityUniqueID = uint64(t.translateUniqueID(int64(entry.SyncedUpdateEntityUniqueID)))
		}
	case *packet.UpdateTrade:
		pk.VillagerUniqueID = t.translateUniqueID(pk.VillagerUniqueID)
		pk.EntityUniqueID = t.translateUniqueID(pk.EntityUniqueID)
	}
}

func (t *SessionTranslator) translateRuntimeID(id uint64) uint64 {
	original := t.originalRuntimeID
	current := t.currentRuntimeID.Load()
	switch {
	case original == id:
		return current
	case current == id:
		return original
	default:
		return id
	}
}

func (t *SessionTranslator) translateUniqueID(id int64) int64 {
	original := t.originalUniqueID
	current := t.currentUniqueID.Load()
	switch {
	case original == id:
		return current
	case current == id:
		return original
	default:
		return id
	}
}

func (t *SessionTranslator) translateEntityLink(x goprotocol.EntityLink) goprotocol.EntityLink {
	x.RiddenEntityUniqueID = t.translateUniqueID(x.RiddenEntityUniqueID)
	x.RiderEntityUniqueID = t.translateUniqueID(x.RiderEntityUniqueID)
	return x
}

func (t *SessionTranslator) translateEntityMetadata(x map[uint32]interface{}) map[uint32]interface{} {
	for k, v := range x {
		switch k {
		case 5:
			x[5] = t.translateUniqueID(v.(int64))
		case 6:
			x[6] = t.translateUniqueID(v.(int64))
		case 17:
			x[17] = t.translateUniqueID(v.(int64))
		case 37:
			x[37] = t.translateUniqueID(v.(int64))
		case 88:
			x[88] = t.translateUniqueID(v.(int64))
		case 124:
			x[124] = t.translateRuntimeID(v.(uint64))
		}
	}
	return x
}
