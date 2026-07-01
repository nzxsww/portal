package protocol

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/sandertv/gophertunnel/minecraft"
	"github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

// BuildLoginBootstrapPackets returns the backend-format packets gophertunnel emits during
// StartGameTimeout, in the same order as (*minecraft.Conn).startGame in gophertunnel v1.56.
func BuildLoginBootstrapPackets(data minecraft.GameData) []packet.Packet {
	var packets []packet.Packet
	if len(data.Dimensions) > 0 {
		packets = append(packets, &packet.DimensionData{Definitions: data.Dimensions})
	}
	packets = append(packets,
		&packet.JigsawStructureData{
			StructureData: map[string]any{
				"processors":     make([]map[string]any, 0),
				"template_pools": make([]map[string]any, 0),
				"jigsaws":        make([]map[string]any, 0),
				"structure_sets": make([]map[string]any, 0),
			},
		},
		&packet.VoxelShapes{},
		buildLoginStartGame(data),
		&packet.ItemRegistry{Items: data.Items},
	)
	return packets
}

func buildLoginStartGame(data minecraft.GameData) *packet.StartGame {
	return &packet.StartGame{
		Difficulty:                   data.Difficulty,
		EntityUniqueID:               data.EntityUniqueID,
		EntityRuntimeID:              data.EntityRuntimeID,
		PlayerGameMode:               data.PlayerGameMode,
		PlayerPosition:               data.PlayerPosition,
		Pitch:                        data.Pitch,
		Yaw:                          data.Yaw,
		WorldSeed:                    data.WorldSeed,
		Dimension:                    data.Dimension,
		WorldSpawn:                   data.WorldSpawn,
		EditorWorldType:              data.EditorWorldType,
		CreatedInEditor:              data.CreatedInEditor,
		ExportedFromEditor:           data.ExportedFromEditor,
		PersonaDisabled:              data.PersonaDisabled,
		CustomSkinsDisabled:          data.CustomSkinsDisabled,
		EmoteChatMuted:               data.EmoteChatMuted,
		GameRules:                    data.GameRules,
		Time:                         data.Time,
		Blocks:                       data.CustomBlocks,
		AchievementsDisabled:         true,
		Generator:                    1,
		EducationFeaturesEnabled:     true,
		MultiPlayerGame:              true,
		MultiPlayerCorrelationID:     uuid.Must(uuid.NewRandom()).String(),
		CommandsEnabled:              true,
		WorldName:                    data.WorldName,
		LANBroadcastEnabled:          true,
		PlayerMovementSettings:       data.PlayerMovementSettings,
		WorldGameMode:                data.WorldGameMode,
		Hardcore:                     data.Hardcore,
		XBLBroadcastMode:             data.XBLBroadcastMode,
		ServerAuthoritativeInventory: data.ServerAuthoritativeInventory,
		PlayerPermissions:            data.PlayerPermissions,
		ServerChunkTickRadius:        data.ChunkRadius,
		Experiments:                  data.Experiments,
		ClientSideGeneration:         data.ClientSideGeneration,
		ChatRestrictionLevel:         data.ChatRestrictionLevel,
		DisablePlayerInteractions:    data.DisablePlayerInteractions,
		BaseGameVersion:              data.BaseGameVersion,
		GameVersion:                  protocol.CurrentVersion,
		UseBlockNetworkIDHashes:      data.UseBlockNetworkIDHashes,
		PropertyData:                 data.PropertyData,
	}
}

// TranslateLoginBootstrap converts login bootstrap packets from backend format to client format.
func TranslateLoginBootstrap(bridge *Bridge, conn *minecraft.Conn, packets []packet.Packet) []packet.Packet {
	if bridge == nil {
		return packets
	}
	out := make([]packet.Packet, 0, len(packets))
	for _, pk := range packets {
		converted := bridge.ToClient(pk, conn)
		if converted != nil {
			out = append(out, converted...)
		}
	}
	return out
}

// StartGameClientTimeout performs the listener-side StartGame handshake for a client whose
// protocol differs from the backend. GameData must already be prepared via PrepareGameData.
func StartGameClientTimeout(conn *minecraft.Conn, bridge *Bridge, data minecraft.GameData, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	return StartGameClientContext(ctx, conn, bridge, data)
}

// StartGameClientContext is the context-aware variant of StartGameClientTimeout.
func StartGameClientContext(ctx context.Context, conn *minecraft.Conn, bridge *Bridge, data minecraft.GameData) error {
	if bridge == nil || bridge.ClientID() == bridge.BackendID() {
		return conn.StartGameContext(ctx, data)
	}
	// gophertunnel WritePacket routes each bootstrap packet through conn.Proto().ConvertFromLatest.
	// Validate the bridge agrees with that path before entering the spawn handshake.
	for _, pk := range BuildLoginBootstrapPackets(data) {
		if err := validateLoginBootstrapPacket(bridge, conn, pk); err != nil {
			return err
		}
	}
	return conn.StartGameContext(ctx, data)
}

func validateLoginBootstrapPacket(bridge *Bridge, conn *minecraft.Conn, pk packet.Packet) error {
	out := bridge.ToClient(pk, conn)
	switch pk.(type) {
	case *packet.JigsawStructureData, *packet.VoxelShapes:
		if out != nil {
			return errLoginBootstrapNotDropped{pk}
		}
	case *packet.StartGame:
		if len(out) != 1 {
			return errLoginBootstrapStartGame{len(out)}
		}
	case *packet.ItemRegistry:
		if len(out) != 1 {
			return errLoginBootstrapItemRegistry{len(out)}
		}
		if _, ok := out[0].(*packet.ItemRegistry); !ok {
			return errLoginBootstrapItemRegistryType{out[0]}
		}
	case *packet.DimensionData:
		if len(out) != 1 {
			return errLoginBootstrapDimensionData{len(out)}
		}
	default:
		if out == nil {
			return errLoginBootstrapUnexpectedDrop{pk}
		}
	}
	return nil
}

type errLoginBootstrapNotDropped struct{ pk packet.Packet }

func (e errLoginBootstrapNotDropped) Error() string {
	return "login bootstrap: expected " + packetName(e.pk) + " to be dropped for 924 client"
}

type errLoginBootstrapStartGame struct{ count int }

func (e errLoginBootstrapStartGame) Error() string {
	return "login bootstrap: expected exactly one StartGame packet for 924 client"
}

type errLoginBootstrapItemRegistry struct{ count int }

func (e errLoginBootstrapItemRegistry) Error() string {
	return "login bootstrap: expected exactly one ItemRegistry packet for 924 client"
}

type errLoginBootstrapItemRegistryType struct{ pk packet.Packet }

func (e errLoginBootstrapItemRegistryType) Error() string {
	return "login bootstrap: expected *packet.ItemRegistry for 924 client, got " + packetName(e.pk)
}

type errLoginBootstrapDimensionData struct{ count int }

func (e errLoginBootstrapDimensionData) Error() string {
	return "login bootstrap: expected exactly one DimensionData packet for 924 client"
}

type errLoginBootstrapUnexpectedDrop struct{ pk packet.Packet }

func (e errLoginBootstrapUnexpectedDrop) Error() string {
	return "login bootstrap: unexpected drop of " + packetName(e.pk) + " for 924 client"
}

func packetName(pk packet.Packet) string {
	if pk == nil {
		return "nil"
	}
	return formatPacketType(pk)
}

func formatPacketType(pk packet.Packet) string {
	return fmt.Sprintf("%T", pk)
}
