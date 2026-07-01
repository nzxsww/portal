package session

import (
	"errors"
	"github.com/paroxity/portal/event"
	"github.com/sandertv/gophertunnel/minecraft"
	goprotocol "github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
	"net"
	"sync"
	"time"
)

// handlePackets handles the packets sent between the client and the server. Processes such as runtime
// translations are also handled here.
func handlePackets(s *Session) {
	go func() {
		defer s.Close()
		for {
			pk, err := s.Conn().ReadPacket()
			if err != nil {
				s.logPacketTrace("[C→S] closing session.")
				if !errors.Is(err, net.ErrClosed) {
					s.log.Errorf("[C→S] failed to read packet from connection: %v", err)
				} else {
					s.log.Debugf("[C→S] client disconnected normally: %v", err)
				}
				return
			}
			s.trace.recordClientRead(pk)
			if s.SessionTranslator != nil {
				s.SessionTranslator.TranslatePacket(pk)
			}

			switch pk := pk.(type) {
			case *packet.BookEdit:
				pk.XUID = ""
			case *packet.PlayerAction:
				if pk.ActionType == goprotocol.PlayerActionDimensionChangeDone {
					if s.transferring.Load() {
						s.serverMu.Lock()
						gameData := s.tempServerConn.GameData()
						s.changeDimension(packet.DimensionOverworld, gameData.PlayerPosition)

						var w sync.WaitGroup
						w.Add(2)
						go func() {
							s.clearEntities()
							s.clearEffects()
							w.Done()
						}()
						go func() {
							s.clearPlayerList()
							s.clearBossBars()
							s.clearScoreboard()
							w.Done()
						}()

						if err := s.writeClientPacket(&packet.MovePlayer{
							EntityRuntimeID: s.SessionTranslator.OriginalRuntimeID(),
							Position:        gameData.PlayerPosition,
							Pitch:           gameData.Pitch,
							Yaw:             gameData.Yaw,
							Mode:            packet.MoveModeReset,
						}); err != nil {
							return
						}
						if err := s.writeClientPacket(&packet.LevelEvent{EventType: packet.LevelEventStopRaining, EventData: 10000}); err != nil {
							return
						}
						if err := s.writeClientPacket(&packet.LevelEvent{EventType: packet.LevelEventStopThunderstorm}); err != nil {
							return
						}
						if err := s.writeClientPacket(&packet.SetDifficulty{Difficulty: uint32(gameData.Difficulty)}); err != nil {
							return
						}
						if err := s.writeClientPacket(&packet.GameRulesChanged{GameRules: gameData.GameRules}); err != nil {
							return
						}
						if err := s.writeClientPacket(&packet.SetPlayerGameType{GameType: gameData.PlayerGameMode}); err != nil {
							return
						}

						w.Wait()

						_ = s.serverConn.Close()

						s.serverConn = s.tempServerConn
						s.bridge = s.tempBridge
						s.tempServerConn = nil
						s.tempBridge = nil
						s.serverMu.Unlock()

						if s.SessionTranslator != nil {
							s.SessionTranslator.UpdateGameData(gameData)
						}

						s.transferring.Store(false)
						s.postTransfer.Store(true)
						s.handler().HandlePostTransfer()

						s.log.Infof("%s finished transferring to %s", s.Conn().IdentityData().DisplayName, s.Server().Name())
						continue
					} else if s.postTransfer.CAS(true, false) {
						continue
					}
				}
			case *packet.Text:
				pk.XUID = ""
			}

			if s.Transferring() {
				continue
			}

			ctx := event.C()
			s.handler().HandleServerBoundPacket(ctx, pk)

			ctx.Continue(func() {
				outPackets := s.translateToBackend(pk)
				s.trace.recordBackendTranslation(pk, outPackets)
				for _, out := range outPackets {
					if err := s.writeBackendPacket(out); err != nil {
						return
					}
				}
			})
		}
	}()

	var serverPkCount int
	spawnTime := time.Now()
	go func() {
		for {
			conn := s.ServerConn()
			pk, err := conn.ReadPacket()
			if err != nil {
				if conn != s.ServerConn() {
					continue
				}
				s.logPacketTrace("[S→C] closing session.")
				s.log.Errorf("[S→C #%d] failed to read packet from server %s: %v", serverPkCount, s.Server().Name(), err)
				ctx := event.C()
				s.handler().HandleServerDisconnect(ctx, err)

				c := false
				ctx.Continue(func() {
					c = true
					if disconnect, ok := errors.Unwrap(err).(minecraft.DisconnectError); ok {
						s.log.Debugf(disconnect.Error())
						_ = s.writeClientPacket(&packet.Disconnect{Message: disconnect.Error()})
					}
					s.Close()
				})
				if c {
					return
				}
				continue
			}
			serverPkCount++
			s.trace.recordServerRead(pk)
			if serverPkCount <= 5 || time.Since(spawnTime) < 3*time.Second {
				s.log.Debugf("[S→C #%d] %T: ID=%d", serverPkCount, pk, pk.ID())
			}
			s.trackEntityTypes(pk)
			outPackets := s.translateToClient(pk)
			s.trace.recordClientTranslation(pk, outPackets)
			for _, out := range outPackets {
				if chunk, ok := out.(*packet.LevelChunk); ok {
					handled, write, action := s.chunks.handle(chunk)
					if action != "" {
						s.log.Debugf("[S→C #%d] debug chunk %s pos=%s dim=%d subchunks=%d raw=%d -> %s",
							serverPkCount, action, chunkPositionLabel(chunk.Position), chunk.Dimension, chunk.SubChunkCount, len(chunk.RawPayload), packetTraceSummary(handled))
					}
					if !write {
						continue
					}
					out = handled
				}
				s.trackClientBoundPacket(out)
				s.debugClientBoundPacket(out)

				ctx := event.C()
				s.handler().HandleClientBoundPacket(ctx, out)

				ctx.Continue(func() {
					_ = s.writeClientPacket(out)
				})
			}
		}
	}()
}

func (s *Session) translateToBackend(pk packet.Packet) []packet.Packet {
	// The client read loop already normalizes session-specific IDs once before
	// invoking handlers. This function only performs protocol bridging.
	if s.bridge == nil {
		return []packet.Packet{pk}
	}
	packets := s.bridge.ToBackend(pk, s.Conn())
	if len(packets) == 0 {
		s.log.Debugf("[C→S] translation dropped %s", packetTraceSummary(pk))
	} else if len(packets) > 1 {
		s.log.Debugf("[C→S] translation split %s", translationLabel(pk, packets))
	}
	return packets
}

func (s *Session) translateToClient(pk packet.Packet) []packet.Packet {
	// No-op: server→client translation is delegated to the gophertunnel
	// clientConn, which calls conn.Proto().ConvertFromLatest(pk, conn) on every
	// WritePacket. Running the bridge here in addition to that would apply
	// Downgrade twice per packet — once against the source (975) runtime IDs and
	// then again on the already-translated (924) ones, which corrupts the
	// output (see the LevelChunk palette double-remap issue).
	//
	// bridge.ToBackend is still wired up in translateToBackend because the
	// backend Conn uses proto975 whose ConvertFromLatest is an identity: we
	// need to upgrade client→backend packets ourselves.
	return []packet.Packet{pk}
}

func (s *Session) trackClientBoundPacket(pk packet.Packet) {
	switch pk := pk.(type) {
	case *packet.AddActor:
		s.entities.Add(pk.EntityUniqueID)
	case *packet.AddItemActor:
		s.entities.Add(pk.EntityUniqueID)
	case *packet.AddPainting:
		s.entities.Add(pk.EntityUniqueID)
	case *packet.AddPlayer:
		s.entities.Add(pk.AbilityData.EntityUniqueID)
	case *packet.BossEvent:
		if pk.EventType == packet.BossEventShow {
			s.bossBars.Add(pk.BossEntityUniqueID)
		} else if pk.EventType == packet.BossEventHide {
			s.bossBars.Remove(pk.BossEntityUniqueID)
		}
	case *packet.MobEffect:
		if pk.Operation == packet.MobEffectAdd {
			s.effects.Add(pk.EffectType)
		} else if pk.Operation == packet.MobEffectRemove {
			s.effects.Remove(pk.EffectType)
		}
	case *packet.PlayerList:
		if pk.ActionType == packet.PlayerListActionAdd {
			for _, e := range pk.Entries {
				s.playerList.Add(e.UUID)
			}
		} else {
			for _, e := range pk.Entries {
				s.playerList.Remove(e.UUID)
			}
		}
	case *packet.RemoveActor:
		s.entities.Remove(pk.EntityUniqueID)
	case *packet.RemoveObjective:
		s.scoreboards.Remove(pk.ObjectiveName)
	case *packet.SetDisplayObjective:
		s.scoreboards.Add(pk.ObjectiveName)
	}
}
