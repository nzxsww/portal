package proto924

import (
	"github.com/google/uuid"
	"github.com/sandertv/gophertunnel/minecraft"
	"github.com/sandertv/gophertunnel/minecraft/nbt"
	goprotocol "github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

// StartGame is the 924-compatible form of packet.StartGame.
// It preserves the legacy wire layout for fields that changed in newer versions.
type StartGame struct {
	packet.StartGame

	forceExperimentalGameplay bool
	serverJoinInformation     goprotocol.Optional[startGameServerJoinInformation924]
}

type startGameGatheringJoinInfo924 struct {
	ExperienceID        string
	ExperienceName      string
	ExperienceWorldID   string
	ExperienceWorldName string
	CreatorID           string
	StoreID             string
}

func (x *startGameGatheringJoinInfo924) Marshal(r goprotocol.IO) {
	r.String(&x.ExperienceID)
	r.String(&x.ExperienceName)
	r.String(&x.ExperienceWorldID)
	r.String(&x.ExperienceWorldName)
	r.String(&x.CreatorID)
	r.String(&x.StoreID)
}

type startGameServerJoinInformation924 struct {
	GatheringJoinInfo goprotocol.Optional[startGameGatheringJoinInfo924]
}

func (x *startGameServerJoinInformation924) Marshal(r goprotocol.IO) {
	goprotocol.OptionalMarshaler(r, &x.GatheringJoinInfo)
}

func (*StartGame) ID() uint32 {
	return packet.IDStartGame
}

func (pk *StartGame) Marshal(io goprotocol.IO) {
	io.Varint64(&pk.EntityUniqueID)
	io.Varuint64(&pk.EntityRuntimeID)
	io.Varint32(&pk.PlayerGameMode)
	io.Vec3(&pk.PlayerPosition)
	io.Float32(&pk.Pitch)
	io.Float32(&pk.Yaw)
	io.Int64(&pk.WorldSeed)
	io.Int16(&pk.SpawnBiomeType)
	io.String(&pk.UserDefinedBiomeName)
	io.Varint32(&pk.Dimension)
	io.Varint32(&pk.Generator)
	io.Varint32(&pk.WorldGameMode)
	io.Bool(&pk.Hardcore)
	io.Varint32(&pk.Difficulty)
	io.BlockPos(&pk.WorldSpawn)
	io.Bool(&pk.AchievementsDisabled)
	io.Varint32(&pk.EditorWorldType)
	io.Bool(&pk.CreatedInEditor)
	io.Bool(&pk.ExportedFromEditor)
	io.Varint32(&pk.DayCycleLockTime)
	io.Varint32(&pk.EducationEditionOffer)
	io.Bool(&pk.EducationFeaturesEnabled)
	io.String(&pk.EducationProductID)
	io.Float32(&pk.RainLevel)
	io.Float32(&pk.LightningLevel)
	io.Bool(&pk.ConfirmedPlatformLockedContent)
	io.Bool(&pk.MultiPlayerGame)
	io.Bool(&pk.LANBroadcastEnabled)
	io.Varint32(&pk.XBLBroadcastMode)
	io.Varint32(&pk.PlatformBroadcastMode)
	io.Bool(&pk.CommandsEnabled)
	io.Bool(&pk.TexturePackRequired)
	goprotocol.FuncSlice(io, &pk.GameRules, io.GameRuleLegacy)
	goprotocol.SliceUint32Length(io, &pk.Experiments)
	io.Bool(&pk.ExperimentsPreviouslyToggled)
	io.Bool(&pk.BonusChestEnabled)
	io.Bool(&pk.StartWithMapEnabled)
	io.Varint32(&pk.PlayerPermissions)
	io.Int32(&pk.ServerChunkTickRadius)
	io.Bool(&pk.HasLockedBehaviourPack)
	io.Bool(&pk.HasLockedTexturePack)
	io.Bool(&pk.FromLockedWorldTemplate)
	io.Bool(&pk.MSAGamerTagsOnly)
	io.Bool(&pk.FromWorldTemplate)
	io.Bool(&pk.WorldTemplateSettingsLocked)
	io.Bool(&pk.OnlySpawnV1Villagers)
	io.Bool(&pk.PersonaDisabled)
	io.Bool(&pk.CustomSkinsDisabled)
	io.Bool(&pk.EmoteChatMuted)
	io.String(&pk.BaseGameVersion)
	io.Int32(&pk.LimitedWorldWidth)
	io.Int32(&pk.LimitedWorldDepth)
	io.Bool(&pk.NewNether)
	goprotocol.Single(io, &pk.EducationSharedResourceURI)
	io.Bool(&pk.forceExperimentalGameplay)
	io.Uint8(&pk.ChatRestrictionLevel)
	io.Bool(&pk.DisablePlayerInteractions)
	io.String(&pk.LevelID)
	io.String(&pk.WorldName)
	io.String(&pk.TemplateContentIdentity)
	io.Bool(&pk.Trial)
	goprotocol.PlayerMoveSettings(io, &pk.PlayerMovementSettings)
	io.Int64(&pk.Time)
	io.Varint32(&pk.EnchantmentSeed)
	goprotocol.Slice(io, &pk.Blocks)
	io.String(&pk.MultiPlayerCorrelationID)
	io.Bool(&pk.ServerAuthoritativeInventory)
	io.String(&pk.GameVersion)
	io.NBT(&pk.PropertyData, nbt.NetworkLittleEndian)
	io.Uint64(&pk.ServerBlockStateChecksum)
	io.UUID(&pk.WorldTemplateID)
	io.Bool(&pk.ClientSideGeneration)
	io.Bool(&pk.UseBlockNetworkIDHashes)
	io.Bool(&pk.ServerAuthoritativeSound)
	goprotocol.OptionalMarshaler(io, &pk.serverJoinInformation)
	io.String(&pk.ServerID)
	io.String(&pk.ScenarioID)
	io.String(&pk.WorldID)
	io.String(&pk.OwnerID)
}

func downgradeStartGame(pk *packet.StartGame, conn *minecraft.Conn) *StartGame {
	converted := &StartGame{StartGame: *pk}
	if conn != nil && conn.ClientData().GameVersion != "" {
		converted.GameVersion = conn.ClientData().GameVersion
	}
	if conn != nil {
		converted.ServerChunkTickRadius = startGameChunkTickRadius(converted.ServerChunkTickRadius, conn.GameData())
	}
	if force, ok := pk.ForceExperimentalGameplay.Value(); ok {
		converted.forceExperimentalGameplay = force
	}
	if joinInfo, ok := pk.ServerJoinInformation.Value(); ok {
		converted.serverJoinInformation = goprotocol.Option(downgradeServerJoinInformation(joinInfo))
	}
	return converted
}

func startGameChunkTickRadius(packetRadius int32, data minecraft.GameData) int32 {
	if packetRadius != 0 {
		return packetRadius
	}
	return data.ChunkRadius
}

func upgradeStartGame(pk *StartGame) *packet.StartGame {
	upgraded := pk.StartGame
	if pk.forceExperimentalGameplay {
		upgraded.ForceExperimentalGameplay = goprotocol.Option(true)
	}
	if joinInfo, ok := pk.serverJoinInformation.Value(); ok {
		upgraded.ServerJoinInformation = goprotocol.Option(upgradeServerJoinInformation(joinInfo))
	}
	return &upgraded
}

func downgradeServerJoinInformation(joinInfo goprotocol.ServerJoinInformation) startGameServerJoinInformation924 {
	var downgraded startGameServerJoinInformation924
	if gathering, ok := joinInfo.GatheringJoinInfo.Value(); ok {
		storeID := ""
		if store, ok := joinInfo.StoreEntryPointInfo.Value(); ok {
			storeID = store.StoreID
		}
		downgraded.GatheringJoinInfo = goprotocol.Option(startGameGatheringJoinInfo924{
			ExperienceID:        gathering.ExperienceID.String(),
			ExperienceName:      gathering.ExperienceName,
			ExperienceWorldID:   gathering.ExperienceWorldID.String(),
			ExperienceWorldName: gathering.ExperienceWorldName,
			CreatorID:           gathering.CreatorID,
			StoreID:             storeID,
		})
	}
	return downgraded
}

func upgradeServerJoinInformation(joinInfo startGameServerJoinInformation924) goprotocol.ServerJoinInformation {
	var upgraded goprotocol.ServerJoinInformation
	if gathering, ok := joinInfo.GatheringJoinInfo.Value(); ok {
		upgraded.GatheringJoinInfo = goprotocol.Option(goprotocol.GatheringJoinInfo{
			ExperienceID:        parseUUIDOrZero(gathering.ExperienceID),
			ExperienceName:      gathering.ExperienceName,
			ExperienceWorldID:   parseUUIDOrZero(gathering.ExperienceWorldID),
			ExperienceWorldName: gathering.ExperienceWorldName,
			CreatorID:           gathering.CreatorID,
		})
		if gathering.StoreID != "" {
			upgraded.StoreEntryPointInfo = goprotocol.Option(goprotocol.StoreEntryPointInfo{
				StoreID: gathering.StoreID,
			})
		}
	}
	return upgraded
}

func parseUUIDOrZero(value string) uuid.UUID {
	parsed, err := uuid.Parse(value)
	if err != nil {
		return uuid.UUID{}
	}
	return parsed
}
