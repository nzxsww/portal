package proto924

import (
	"bytes"
	"testing"

	"github.com/google/uuid"
	"github.com/sandertv/gophertunnel/minecraft"
	"github.com/sandertv/gophertunnel/minecraft/nbt"
	goprotocol "github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

// TestConvertToLatest_PlayerEnchantOptions verifies conversion from 924 format to standard.
func TestConvertToLatest_PlayerEnchantOptions(t *testing.T) {
	p := Protocol{}

	pk := &PlayerEnchantOptions{
		Options: []EnchantOption{
			{Cost: 30, Enchantments: goprotocol.ItemEnchantments{Slot: 0}, Name: "test", RecipeNetworkID: 1},
		},
	}

	result := p.ConvertToLatest(pk, nil)
	if len(result) != 1 {
		t.Fatalf("expected 1 packet, got %d", len(result))
	}
	std, ok := result[0].(*packet.PlayerEnchantOptions)
	if !ok {
		t.Fatalf("expected *packet.PlayerEnchantOptions, got %T", result[0])
	}
	if len(std.Options) != 1 {
		t.Fatalf("expected 1 option, got %d", len(std.Options))
	}
	if std.Options[0].Cost != 30 {
		t.Fatalf("expected Cost 30, got %d", std.Options[0].Cost)
	}
}

// TestConvertToLatest_OtherPackets verifies non-924 packets pass through unchanged.
func TestConvertToLatest_OtherPackets(t *testing.T) {
	p := Protocol{}

	// StartGame upgrades from the 924 wrapper back to the modern packet.
	sg := &StartGame{StartGame: packet.StartGame{GameVersion: "1.26.2"}}
	result := p.ConvertToLatest(sg, nil)
	if len(result) != 1 {
		t.Fatalf("expected 1 packet, got %d", len(result))
	}
	if result[0].(*packet.StartGame).GameVersion != "1.26.2" {
		t.Fatalf("expected GameVersion unchanged, got %s", result[0].(*packet.StartGame).GameVersion)
	}

	// MovePlayer should pass through.
	mp := &packet.MovePlayer{EntityRuntimeID: 123}
	result = p.ConvertToLatest(mp, nil)
	if len(result) != 1 {
		t.Fatalf("expected 1 packet, got %d", len(result))
	}
	if result[0].(*packet.MovePlayer).EntityRuntimeID != 123 {
		t.Fatal("expected MovePlayer unchanged")
	}
}

// TestConvertFromLatest_StartGame verifies GameVersion override in ConvertFromLatest.
func TestConvertFromLatest_StartGame(t *testing.T) {
	p := Protocol{}

	// Without conn, GameVersion should pass through unchanged in the wrapper.
	sg := &packet.StartGame{GameVersion: "1.26.20"}
	result := p.ConvertFromLatest(sg, nil)
	if len(result) != 1 {
		t.Fatalf("expected 1 packet, got %d", len(result))
	}
	converted, ok := result[0].(*StartGame)
	if !ok {
		t.Fatalf("expected *StartGame, got %T", result[0])
	}
	if converted.GameVersion != "1.26.20" {
		t.Fatalf("expected GameVersion 1.26.20, got %s", converted.GameVersion)
	}
}

func TestStartGameChunkTickRadius(t *testing.T) {
	data := minecraft.GameData{ChunkRadius: 8}

	if got := startGameChunkTickRadius(0, data); got != 8 {
		t.Fatalf("expected fallback ChunkRadius 8, got %d", got)
	}
	if got := startGameChunkTickRadius(12, data); got != 12 {
		t.Fatalf("expected explicit packet radius 12, got %d", got)
	}
}

func TestConvertFromLatest_StartGame_Uses924WireFormat(t *testing.T) {
	p := Protocol{}

	experienceID := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	worldID := uuid.MustParse("22222222-2222-2222-2222-222222222222")
	targetID := uuid.MustParse("33333333-3333-3333-3333-333333333333")

	sg := &packet.StartGame{
		EntityUniqueID:            1,
		EntityRuntimeID:           2,
		PlayerPosition:            [3]float32{1, 2, 3},
		WorldSpawn:                goprotocol.BlockPos{10, 64, 10},
		ForceExperimentalGameplay: goprotocol.Option(true),
		LevelID:                   "level",
		WorldName:                 "world",
		GameVersion:               "1.26.20",
		ServerJoinInformation: goprotocol.Option(goprotocol.ServerJoinInformation{
			GatheringJoinInfo: goprotocol.Option(goprotocol.GatheringJoinInfo{
				ExperienceID:        experienceID,
				ExperienceName:      "exp",
				ExperienceWorldID:   worldID,
				ExperienceWorldName: "world-name",
				CreatorID:           "creator",
				TargetID:            targetID,
				ScenarioID:          "scenario",
				ServerID:            "server",
			}),
			StoreEntryPointInfo: goprotocol.Option(goprotocol.StoreEntryPointInfo{
				StoreID:   "store-id",
				StoreName: "store-name",
			}),
			PresenceInfo: goprotocol.Option(goprotocol.PresenceInfo{
				ExperienceName: "presence-exp",
				WorldName:      "presence-world",
			}),
		}),
	}

	result := p.ConvertFromLatest(sg, nil)
	if len(result) != 1 {
		t.Fatalf("expected 1 packet, got %d", len(result))
	}

	actual := marshalProto924Packet(t, p, result[0])
	expected := marshalLegacyStartGamePayload(t, p, sg)

	if !bytes.Equal(actual, expected) {
		t.Fatalf("expected StartGame payload to match 924 wire format\nactual:   %x\nexpected: %x", actual, expected)
	}
}

// TestConvertFromLatest_DropNewerPackets verifies that packets introduced after 924 are dropped.
func TestConvertFromLatest_DropNewerPackets(t *testing.T) {
	p := Protocol{}

	packets := []packet.Packet{
		&packet.ClientBoundDataStore{},
		&packet.ServerBoundDataStore{},
		&packet.ResourcePacksReadyForValidation{},
		&packet.JigsawStructureData{},
		&packet.TrimData{},
	}

	for _, pk := range packets {
		result := p.ConvertFromLatest(pk, nil)
		if result != nil {
			t.Fatalf("expected nil (dropped) for %T, got %d packets", pk, len(result))
		}
	}
}

func TestConvertFromLatest_PassThroughAbilitiesPackets(t *testing.T) {
	p := Protocol{}

	packets := []packet.Packet{
		&packet.UpdateAbilities{},
		&packet.UpdateAdventureSettings{},
	}

	for _, pk := range packets {
		result := p.ConvertFromLatest(pk, nil)
		if len(result) != 1 {
			t.Fatalf("expected 1 packet for %T, got %d", pk, len(result))
		}
		if result[0] != pk {
			t.Fatalf("expected %T to pass through unchanged", pk)
		}
	}
}

// TestConvertFromLatest_PlayerEnchantOptions verifies conversion from standard to 924 format.
func TestConvertFromLatest_PlayerEnchantOptions(t *testing.T) {
	p := Protocol{}

	pk := &packet.PlayerEnchantOptions{
		Options: []goprotocol.EnchantmentOption{
			{Cost: 30, Enchantments: goprotocol.ItemEnchantments{Slot: 0}, Name: "test", RecipeNetworkID: 1},
		},
	}

	result := p.ConvertFromLatest(pk, nil)
	if len(result) != 1 {
		t.Fatalf("expected 1 packet, got %d", len(result))
	}
	p924, ok := result[0].(*PlayerEnchantOptions)
	if !ok {
		t.Fatalf("expected *PlayerEnchantOptions, got %T", result[0])
	}
	if len(p924.Options) != 1 {
		t.Fatalf("expected 1 option, got %d", len(p924.Options))
	}
	if p924.Options[0].Cost != 30 {
		t.Fatalf("expected Cost 30, got %d", p924.Options[0].Cost)
	}
}

func TestConvertFromLatest_SetActorData(t *testing.T) {
	p := Protocol{}

	pk := &packet.SetActorData{
		EntityRuntimeID: 3,
		EntityMetadata: map[uint32]any{
			7:  int16(300),
			37: int64(1234),
		},
		Tick: 42,
	}

	result := p.ConvertFromLatest(pk, nil)
	if len(result) != 1 {
		t.Fatalf("expected 1 packet, got %d", len(result))
	}

	p924, ok := result[0].(*SetActorData)
	if !ok {
		t.Fatalf("expected *SetActorData, got %T", result[0])
	}
	if p924.EntityRuntimeID != 3 {
		t.Fatalf("expected runtime ID 3, got %d", p924.EntityRuntimeID)
	}
	if len(p924.EntityMetadata) != 2 {
		t.Fatalf("expected 2 metadata entries, got %d", len(p924.EntityMetadata))
	}
	if got := p924.EntityMetadata[7]; got != int16(300) {
		t.Fatalf("expected air supply 300, got %#v", got)
	}
}

func TestConvertToLatest_SetActorData(t *testing.T) {
	p := Protocol{}

	pk := &SetActorData{
		EntityRuntimeID: 9,
		EntityMetadata: map[uint32]any{
			42: int16(400),
		},
	}

	result := p.ConvertToLatest(pk, nil)
	if len(result) != 1 {
		t.Fatalf("expected 1 packet, got %d", len(result))
	}

	std, ok := result[0].(*packet.SetActorData)
	if !ok {
		t.Fatalf("expected *packet.SetActorData, got %T", result[0])
	}
	if std.EntityRuntimeID != 9 {
		t.Fatalf("expected runtime ID 9, got %d", std.EntityRuntimeID)
	}
	if got := std.EntityMetadata[42]; got != int16(400) {
		t.Fatalf("expected metadata[42] = 400, got %#v", got)
	}
	if len(std.EntityProperties.IntegerProperties) != 0 || len(std.EntityProperties.FloatProperties) != 0 {
		t.Fatalf("expected no entity properties, got ints=%d floats=%d", len(std.EntityProperties.IntegerProperties), len(std.EntityProperties.FloatProperties))
	}
	if std.Tick != 0 {
		t.Fatalf("expected tick 0, got %d", std.Tick)
	}
}

func TestConvertFromLatest_InventorySlot(t *testing.T) {
	p := Protocol{}

	pk := &packet.InventorySlot{
		WindowID: 1,
		Slot:     2,
		Container: goprotocol.Option(goprotocol.FullContainerName{
			ContainerID: 3,
		}),
		StorageItem: goprotocol.Option(goprotocol.ItemInstance{
			Stack: goprotocol.ItemStack{
				BlockRuntimeID: 123,
			},
		}),
		NewItem: goprotocol.ItemInstance{
			Stack: goprotocol.ItemStack{
				BlockRuntimeID: 456,
			},
		},
	}

	result := p.ConvertFromLatest(pk, nil)
	if len(result) != 1 {
		t.Fatalf("expected 1 packet, got %d", len(result))
	}

	p924, ok := result[0].(*InventorySlot)
	if !ok {
		t.Fatalf("expected *InventorySlot, got %T", result[0])
	}
	if p924.WindowID != 1 || p924.Slot != 2 {
		t.Fatalf("expected WindowID 1, Slot 2, got %d, %d", p924.WindowID, p924.Slot)
	}
	if p924.Container.ContainerID != 3 {
		t.Fatalf("expected ContainerID 3, got %d", p924.Container.ContainerID)
	}
	if p924.StorageItem.Stack.BlockRuntimeID != 123 {
		t.Fatalf("expected StorageItem BlockRuntimeID 123, got %d", p924.StorageItem.Stack.BlockRuntimeID)
	}
	if p924.NewItem.Stack.BlockRuntimeID != 456 {
		t.Fatalf("expected NewItem BlockRuntimeID 456, got %d", p924.NewItem.Stack.BlockRuntimeID)
	}
}

func TestConvertToLatest_InventorySlot(t *testing.T) {
	p := Protocol{}

	pk := &InventorySlot{
		WindowID: 5,
		Slot:     6,
		Container: goprotocol.FullContainerName{
			ContainerID: 7,
		},
		StorageItem: goprotocol.ItemInstance{
			Stack: goprotocol.ItemStack{
				BlockRuntimeID: 789,
			},
		},
		NewItem: goprotocol.ItemInstance{
			Stack: goprotocol.ItemStack{
				BlockRuntimeID: 101,
			},
		},
	}

	result := p.ConvertToLatest(pk, nil)
	if len(result) != 1 {
		t.Fatalf("expected 1 packet, got %d", len(result))
	}

	std, ok := result[0].(*packet.InventorySlot)
	if !ok {
		t.Fatalf("expected *packet.InventorySlot, got %T", result[0])
	}
	if std.WindowID != 5 || std.Slot != 6 {
		t.Fatalf("expected WindowID 5, Slot 6, got %d, %d", std.WindowID, std.Slot)
	}
	c, ok := std.Container.Value()
	if !ok || c.ContainerID != 7 {
		t.Fatalf("expected ContainerID 7, got ok=%v, val=%v", ok, c)
	}
	s, ok := std.StorageItem.Value()
	if !ok || s.Stack.BlockRuntimeID != 789 {
		t.Fatalf("expected StorageItem runtime ID 789, got ok=%v, val=%v", ok, s)
	}
	if std.NewItem.Stack.BlockRuntimeID != 101 {
		t.Fatalf("expected NewItem runtime ID 101, got %d", std.NewItem.Stack.BlockRuntimeID)
	}
}

// TestPackets verifies that Packet() builds the correct pool.
func TestPackets(t *testing.T) {
	p := Protocol{}

	pool := p.Packets(false) // server-side

	// Should have ItemRegistry — it is part of the 924 login sequence.
	if _, ok := pool[packet.IDItemRegistry]; !ok {
		t.Fatal("pool should contain ItemRegistry")
	}

	// Should NOT have newer post-login-only packets.
	if _, ok := pool[packet.IDVoxelShapes]; ok {
		t.Fatal("pool should not contain VoxelShapes")
	}

	// Should have common packets.
	if _, ok := pool[packet.IDStartGame]; !ok {
		t.Fatal("pool should contain StartGame")
	}
	if _, ok := pool[packet.IDMovePlayer]; !ok {
		t.Fatal("pool should contain MovePlayer")
	}

	// Should have custom StartGame.
	ctor, ok := pool[packet.IDStartGame]
	if !ok {
		t.Fatal("pool should contain StartGame")
	}
	pk := ctor()
	if _, ok := pk.(*StartGame); !ok {
		t.Fatalf("expected *StartGame, got %T", pk)
	}

	// Should have custom PlayerEnchantOptions.
	ctor, ok = pool[packet.IDPlayerEnchantOptions]
	if !ok {
		t.Fatal("pool should contain PlayerEnchantOptions")
	}
	pk = ctor()
	if _, ok := pk.(*PlayerEnchantOptions); !ok {
		t.Fatalf("expected *PlayerEnchantOptions, got %T", pk)
	}

	ctor, ok = pool[packet.IDSetActorData]
	if !ok {
		t.Fatal("pool should contain SetActorData")
	}
	pk = ctor()
	if _, ok := pk.(*SetActorData); !ok {
		t.Fatalf("expected *SetActorData, got %T", pk)
	}
}

// TestNewReaderWriter verifies that NewReader/NewWriter return the correct types.
func TestNewReaderWriter(t *testing.T) {
	p := Protocol{}

	// These should return *reader and *writer without error.
	// We can test this by checking the interface compliance.
	var buf []byte
	r := p.NewReader(&readWriter{buf: &buf}, 0, false)
	w := p.NewWriter(&readWriter{buf: &buf}, 0)

	if r == nil {
		t.Fatal("NewReader returned nil")
	}
	if w == nil {
		t.Fatal("NewWriter returned nil")
	}
}

// nopProtocol implements minecraft.Protocol but does nothing for conversions.
// Used as a Next protocol to avoid test dependencies on proto975.
type nopProtocol struct{}

func (nopProtocol) ID() int32   { return -1 }
func (nopProtocol) Ver() string { return "test" }
func (nopProtocol) Packets(listener bool) packet.Pool {
	return packet.NewServerPool()
}
func (nopProtocol) NewReader(r minecraft.ByteReader, shieldID int32, enableLimits bool) goprotocol.IO {
	return nil
}
func (nopProtocol) NewWriter(w minecraft.ByteWriter, shieldID int32) goprotocol.IO { return nil }
func (nopProtocol) ConvertToLatest(pk packet.Packet, _ *minecraft.Conn) []packet.Packet {
	return []packet.Packet{pk}
}
func (nopProtocol) ConvertFromLatest(pk packet.Packet, _ *minecraft.Conn) []packet.Packet {
	return []packet.Packet{pk}
}

// readWriter is a minimal implementation of both ByteReader and ByteWriter for testing.
type readWriter struct {
	buf *[]byte
}

func (rw *readWriter) ReadByte() (byte, error) {
	if len(*rw.buf) == 0 {
		return 0, nil
	}
	b := (*rw.buf)[0]
	*rw.buf = (*rw.buf)[1:]
	return b, nil
}

func (rw *readWriter) WriteByte(b byte) error {
	*rw.buf = append(*rw.buf, b)
	return nil
}

func (rw *readWriter) Read(b []byte) (int, error) {
	n := copy(b, *rw.buf)
	*rw.buf = (*rw.buf)[n:]
	return n, nil
}

func (rw *readWriter) Write(b []byte) (int, error) {
	*rw.buf = append(*rw.buf, b...)
	return len(b), nil
}

// Check interfaces.
var _ minecraft.ByteReader = (*readWriter)(nil)
var _ minecraft.ByteWriter = (*readWriter)(nil)

func marshalProto924Packet(t *testing.T, p Protocol, pk packet.Packet) []byte {
	t.Helper()

	var buf []byte
	pk.Marshal(p.NewWriter(&readWriter{buf: &buf}, 0))
	return append([]byte(nil), buf...)
}

type legacyGatheringJoinInfo struct {
	ExperienceID        string
	ExperienceName      string
	ExperienceWorldID   string
	ExperienceWorldName string
	CreatorID           string
	StoreID             string
}

func (x *legacyGatheringJoinInfo) Marshal(r goprotocol.IO) {
	r.String(&x.ExperienceID)
	r.String(&x.ExperienceName)
	r.String(&x.ExperienceWorldID)
	r.String(&x.ExperienceWorldName)
	r.String(&x.CreatorID)
	r.String(&x.StoreID)
}

type legacyServerJoinInformation struct {
	GatheringJoinInfo goprotocol.Optional[legacyGatheringJoinInfo]
}

func (x *legacyServerJoinInformation) Marshal(r goprotocol.IO) {
	goprotocol.OptionalMarshaler(r, &x.GatheringJoinInfo)
}

func marshalLegacyStartGamePayload(t *testing.T, p Protocol, pk *packet.StartGame) []byte {
	t.Helper()

	var buf []byte
	io := p.NewWriter(&readWriter{buf: &buf}, 0)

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

	forceExperimentalGameplay, _ := pk.ForceExperimentalGameplay.Value()
	io.Bool(&forceExperimentalGameplay)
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

	var legacyJoinInfo goprotocol.Optional[legacyServerJoinInformation]
	if joinInfo, ok := pk.ServerJoinInformation.Value(); ok {
		legacy := legacyServerJoinInformation{}
		if gathering, ok := joinInfo.GatheringJoinInfo.Value(); ok {
			storeID := ""
			if store, ok := joinInfo.StoreEntryPointInfo.Value(); ok {
				storeID = store.StoreID
			}
			legacy.GatheringJoinInfo = goprotocol.Option(legacyGatheringJoinInfo{
				ExperienceID:        gathering.ExperienceID.String(),
				ExperienceName:      gathering.ExperienceName,
				ExperienceWorldID:   gathering.ExperienceWorldID.String(),
				ExperienceWorldName: gathering.ExperienceWorldName,
				CreatorID:           gathering.CreatorID,
				StoreID:             storeID,
			})
		}
		legacyJoinInfo = goprotocol.Option(legacy)
	}
	goprotocol.OptionalMarshaler(io, &legacyJoinInfo)
	io.String(&pk.ServerID)
	io.String(&pk.ScenarioID)
	io.String(&pk.WorldID)
	io.String(&pk.OwnerID)

	return append([]byte(nil), buf...)
}
