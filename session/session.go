package session

import (
	"errors"
	"github.com/go-gl/mathgl/mgl32"
	"github.com/google/uuid"
	"github.com/paroxity/portal/event"
	"github.com/paroxity/portal/internal"
	portalprotocol "github.com/paroxity/portal/protocol"
	"github.com/paroxity/portal/server"
	"github.com/sandertv/gophertunnel/minecraft"
	goprotocol "github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
	"github.com/scylladb/go-set/b16set"
	"github.com/scylladb/go-set/i32set"
	"github.com/scylladb/go-set/i64set"
	"github.com/scylladb/go-set/strset"
	"go.uber.org/atomic"
	"os"
	"sync"
	"time"
)

// Session stores the data for an active session on the proxy.
type Session struct {
	*portalprotocol.SessionTranslator

	log    internal.Logger
	conn   *minecraft.Conn
	store  *Store
	trace  *packetTrace
	chunks debugChunkMode

	protocols *portalprotocol.Chain
	bridge    *portalprotocol.Bridge

	hMutex sync.RWMutex
	// h holds the current handler of the session.
	h Handler

	loginMu        sync.RWMutex
	serverMu       sync.RWMutex
	server         *server.Server
	serverConn     *minecraft.Conn
	tempServerConn *minecraft.Conn
	tempBridge     *portalprotocol.Bridge

	entities    *i64set.Set
	playerList  *b16set.Set
	effects     *i32set.Set
	bossBars    *i64set.Set
	scoreboards *strset.Set
	entityTypes map[uint64]string

	uuid uuid.UUID

	transferring atomic.Bool
	postTransfer atomic.Bool
	once         sync.Once
}

// New creates a new Session with the provided connection. If autoLogin is true, the session will
// automatically dial the backend server and perform the login handshake. When false, the session is
// returned before login and the caller must set a Handler and call Login() manually.
func New(conn *minecraft.Conn, store *Store, loadBalancer LoadBalancer, log internal.Logger, protocols *portalprotocol.Chain, autoLogin bool) (s *Session, err error) {
	if protocols == nil {
		protocols = portalprotocol.DefaultCatalog()
	}
	s = &Session{
		log:       log,
		conn:      conn,
		store:     store,
		protocols: protocols,
		trace:     newPacketTrace(),
		chunks:    newDebugChunkMode(os.Getenv("PORTAL_DEBUG_CHUNKS")),

		entities:    i64set.New(),
		playerList:  b16set.New(),
		effects:     i32set.New(),
		bossBars:    i64set.New(),
		scoreboards: strset.New(),
		entityTypes: make(map[uint64]string),

		h:    NopHandler{},
		uuid: uuid.MustParse(conn.IdentityData().Identity),
	}
	if s.chunks.enabled() {
		log.Infof("debug chunk mode enabled via PORTAL_DEBUG_CHUNKS=%q", os.Getenv("PORTAL_DEBUG_CHUNKS"))
	}

	store.Store(s)
	defer func() {
		if err != nil {
			store.Delete(s.UUID())
		}
	}()

	srv := loadBalancer.FindServer(s)
	if srv == nil {
		return s, errors.New("load balancer did not return a server for the player to join")
	}
	srv.IncrementPlayerCount()
	s.server = srv

	s.loginMu.Lock()
	if autoLogin {
		go func() {
			defer s.loginMu.Unlock()
			srvConn, bridge, err := s.dial(srv)
			if err != nil {
				log.Errorf("failed to dial server %s: %w", srv.Address(), err)
				return
			}

			s.serverConn = srvConn
			s.bridge = bridge
			s.SessionTranslator = portalprotocol.NewSessionTranslator(srvConn.GameData())
			if err = s.login(); err != nil {
				_ = srvConn.Close()
				log.Errorf("failed to login to server %s: %+v", srv.Address(), err)
				go s.Close()
				return
			}
			log.Infof("%s has been connected to server %s", conn.IdentityData().DisplayName, srv.Name())

			handlePackets(s)
		}()
	}
	// When autoLogin is false, loginMu remains locked and the caller must call Login() to proceed.
	return s, nil
}

// Login performs the login handshake with the backend server. It dials the server, performs the
// StartGame/DoSpawn handshake, and starts packet handling. The session's Handler is called with
// HandleStartGame before the StartGame packet is sent to the client.
// This method blocks until login completes. It must only be called when AutoLogin was false.
func (s *Session) Login() error {
	defer s.loginMu.Unlock()

	srvConn, bridge, err := s.dial(s.server)
	if err != nil {
		return err
	}

	s.serverConn = srvConn
	s.bridge = bridge
	s.SessionTranslator = portalprotocol.NewSessionTranslator(srvConn.GameData())
	if err = s.login(); err != nil {
		_ = srvConn.Close()
		return err
	}

	s.log.Infof("%s has been connected to server %s", s.conn.IdentityData().DisplayName, s.server.Name())
	handlePackets(s)
	return nil
}

// dial dials a new connection to the provided server. It then returns the connection between the proxy and
// that server, along with any error that may have occurred.
func (s *Session) dial(srv *server.Server) (*minecraft.Conn, *portalprotocol.Bridge, error) {
	i := s.conn.IdentityData()
	i.XUID = ""
	protocolID, err := s.resolveServerProtocol(srv)
	if err != nil {
		return nil, nil, err
	}
	proto, ok := s.protocols.Lookup(protocolID.Int32())
	if !ok {
		return nil, nil, errors.New("resolved backend protocol is not registered")
	}

	cd := s.conn.ClientData()
	cd.GameVersion = proto.Ver()
	s.log.Debugf("dialing %s (%s) with protocol %d...", srv.Name(), srv.Address(), proto.ID())
	c, err := minecraft.Dialer{
		ClientData:   cd,
		IdentityData: i,
		Protocol:     proto,
	}.Dial("raknet", srv.Address())
	if err != nil {
		s.log.Errorf("dial to %s (%s) failed: %v", srv.Name(), srv.Address(), err)
		return nil, nil, err
	}
	srv.SetDetectedProtocol(protocolID)
	bridge := portalprotocol.NewBridge(s.protocols, portalprotocol.ID(s.conn.Proto().ID()), protocolID)
	s.log.Debugf("dial to %s (%s) succeeded (backend version: %s, protocol: %d)", srv.Name(), srv.Address(), c.Proto().Ver(), c.Proto().ID())
	return c, bridge, nil
}

// login performs the initial login sequence for the session.
func (s *Session) login() (err error) {
	gameData := s.serverConn.GameData()

	s.log.Infof("login: server game data: %d items, %d custom blocks, EntityRuntimeID=%d, Dimension=%d, ChunkRadius=%d",
		len(gameData.Items), len(gameData.CustomBlocks), gameData.EntityRuntimeID, gameData.Dimension, gameData.ChunkRadius)
	if len(gameData.Dimensions) > 0 {
		s.log.Infof("login: server provides %d custom dimensions", len(gameData.Dimensions))
	}
	if gameData.WorldSpawn != (goprotocol.BlockPos{}) {
		s.log.Infof("login: world spawn at (%d, %d, %d)", gameData.WorldSpawn[0], gameData.WorldSpawn[1], gameData.WorldSpawn[2])
	}

	if s.bridge != nil {
		gameData = portalprotocol.PrepareGameData(s.bridge.ClientID(), s.bridge.BackendID(), gameData)
	}

	ctx := event.C()
	s.handler().HandleStartGame(ctx, &gameData)

	s.log.Infof("login: after HandleStartGame: Dimensions=%v, UseBlockNetworkIDHashes=%v, Experiments=%v, PropertyData=%v, ChunkRadius=%d, PlayerPermissions=%d",
		gameData.Dimensions, gameData.UseBlockNetworkIDHashes, len(gameData.Experiments), gameData.PropertyData != nil, gameData.ChunkRadius, gameData.PlayerPermissions)

	var (
		g        sync.WaitGroup
		startErr error
		spawnErr error
	)
	g.Add(2)
	go func() {
		s.log.Debugf("login: calling StartGameClientTimeout (Version=%q, %d items)...", gameData.BaseGameVersion, len(gameData.Items))
		startErr = portalprotocol.StartGameClientTimeout(s.conn, s.bridge, gameData, time.Minute)
		if startErr != nil {
			s.log.Errorf("login: StartGameClientTimeout failed: %v", startErr)
		} else {
			s.log.Infof("login: StartGameClientTimeout succeeded")
		}
		g.Done()
	}()
	go func() {
		spawnErr = s.serverConn.DoSpawnTimeout(time.Minute)
		if spawnErr != nil {
			s.log.Errorf("login: DoSpawnTimeout failed: %v", spawnErr)
		}
		g.Done()
	}()
	g.Wait()
	if startErr != nil {
		return startErr
	}
	if spawnErr != nil {
		return spawnErr
	}
	if gameData.EntityRuntimeID != 0 {
		s.entityTypes[gameData.EntityRuntimeID] = "player:" + s.conn.IdentityData().DisplayName
	}
	return nil
}

func (s *Session) resolveServerProtocol(srv *server.Server) (portalprotocol.ID, error) {
	if id, err := s.protocols.ResolveProtocol(srv.ConfiguredProtocol(), srv.ConfiguredVersion()); err != nil {
		return 0, err
	} else if !id.IsZero() {
		return id, nil
	}
	if detected := srv.DetectedProtocol(); !detected.IsZero() {
		return detected, nil
	}
	if !srv.DiscoverProtocol() {
		if latest := s.protocols.Latest(); latest != nil {
			return portalprotocol.ID(latest.ID()), nil
		}
		return 0, errors.New("no protocol catalog available for backend resolution")
	}
	var errs []error
	for _, candidate := range s.protocols.CandidateIDsDescending() {
		proto, ok := s.protocols.Lookup(candidate.Int32())
		if !ok {
			continue
		}
		cd := s.conn.ClientData()
		cd.GameVersion = proto.Ver()
		_, err := minecraft.Dialer{
			ClientData:   cd,
			IdentityData: s.conn.IdentityData(),
			Protocol:     proto,
		}.Dial("raknet", srv.Address())
		if err == nil {
			srv.SetDetectedProtocol(candidate)
			return candidate, nil
		}
		errs = append(errs, err)
	}
	if len(errs) == 0 {
		return 0, errors.New("backend discovery failed without candidates")
	}
	return 0, errs[len(errs)-1]
}

// waitForLogin uses the login mutex to wait for the login to complete. If the player is still logging in, loginMu will
// be locked causing this method to block until the login is complete.
func (s *Session) waitForLogin() {
	s.loginMu.RLock()
	s.loginMu.RUnlock()
}

// Conn returns the active connection for the session.
func (s *Session) Conn() *minecraft.Conn {
	s.waitForLogin()
	return s.conn
}

// EarlyConn returns the underlying minecraft.Conn without waiting for login.
// The connection is set in the constructor before the login lock is acquired,
// so it is safe to call before Login(). This is useful for code that needs
// the player's identity data to set up logging before dialling the backend.
func (s *Session) EarlyConn() *minecraft.Conn {
	return s.conn
}

// Server returns the server the session is currently connected to.
func (s *Session) Server() *server.Server {
	s.waitForLogin()
	s.serverMu.RLock()
	defer s.serverMu.RUnlock()
	return s.server
}

// ServerConn returns the connection for the session's current server.
func (s *Session) ServerConn() *minecraft.Conn {
	s.waitForLogin()
	s.serverMu.RLock()
	defer s.serverMu.RUnlock()
	return s.serverConn
}

// UUID returns the UUID from the session's connection.
func (s *Session) UUID() uuid.UUID {
	return s.uuid
}

// Handle sets the handler for the current session which can be used to handle different events from the
// session. If the handler is nil, a NopHandler is used instead.
func (s *Session) Handle(h Handler) {
	s.hMutex.Lock()
	defer s.hMutex.Unlock()

	if h == nil {
		h = NopHandler{}
	}
	s.h = h
}

// Transfer transfers the session to the provided server, returning any error that may have occurred during
// the initial transfer.
func (s *Session) Transfer(srv *server.Server) (err error) {
	s.waitForLogin()
	if !s.transferring.CAS(false, true) {
		return errors.New("already being transferred")
	}

	s.log.Infof("%s is being transferred from %s to %s", s.conn.IdentityData().DisplayName, s.Server().Name(), srv.Name())

	ctx := event.C()
	s.handler().HandleTransfer(ctx, srv)

	ctx.Continue(func() {
		conn, bridge, err := s.dial(srv)
		if err != nil {
			return
		}
		if err = conn.DoSpawnTimeout(time.Minute); err != nil {
			return
		}

		s.serverMu.Lock()
		s.tempServerConn = conn
		s.tempBridge = bridge
		s.serverMu.Unlock()

		var proxyDimension int32
		for _, dimension := range []int32{packet.DimensionOverworld, packet.DimensionNether, packet.DimensionEnd} {
			if dimension != s.serverConn.GameData().Dimension && dimension != conn.GameData().Dimension {
				proxyDimension = dimension
				break
			}
		}

		pos := s.conn.GameData().PlayerPosition
		s.changeDimension(proxyDimension, pos)

		chunkX := int32(pos.X()) >> 4
		chunkZ := int32(pos.Z()) >> 4
		for x := int32(-1); x <= 1; x++ {
			for z := int32(-1); z <= 1; z++ {
				_ = s.conn.WritePacket(&packet.LevelChunk{
					Position:      goprotocol.ChunkPos{chunkX + x, chunkZ + z},
					Dimension:     packet.DimensionNether,
					SubChunkCount: 1,
					RawPayload:    emptyChunk(proxyDimension),
				})
			}
		}

		s.serverMu.Lock()
		s.server.DecrementPlayerCount()
		s.server = srv
		s.server.IncrementPlayerCount()
		s.serverMu.Unlock()
	})

	ctx.Stop(func() {
		s.setTransferring(false)
	})

	return
}

// Transferring returns if the session is currently transferring to a different server or not.
func (s *Session) Transferring() bool {
	return s.transferring.Load()
}

// setTransferring sets if the session is transferring to a different server.
func (s *Session) setTransferring(v bool) {
	s.transferring.Store(v)
}

// handler() returns the handler connected to the session.
func (s *Session) handler() Handler {
	s.hMutex.RLock()
	defer s.hMutex.RUnlock()
	return s.h
}

// Close closes the session and any linked connections/counters.
func (s *Session) Close() {
	s.once.Do(func() {
		if s.trace != nil {
			if snapshot, ok := s.trace.snapshotAndMarkLogged(); ok {
				s.log.Errorf("session closing from %s %s", closeCaller(), snapshot)
			} else {
				s.log.Errorf("session closing from %s", closeCaller())
			}
		} else {
			s.log.Errorf("session closing from %s", closeCaller())
		}
		s.handler().HandleQuit()
		s.Handle(NopHandler{})

		s.store.Delete(s.UUID())

		_ = s.conn.Close()
		if s.serverConn != nil {
			_ = s.serverConn.Close()
		}
		if s.tempServerConn != nil {
			_ = s.tempServerConn.Close()
		}

		if s.server != nil {
			s.server.DecrementPlayerCount()
		}
	})
}

// Disconnect disconnects the session from the proxy and shows them the provided message. If the message is empty, the
// player will be immediately sent to the server list instead of seeing the disconnect screen.
func (s *Session) Disconnect(message string) {
	_ = s.conn.WritePacket(&packet.Disconnect{
		HideDisconnectionScreen: message == "",
		Message:                 message,
	})
	s.Close()
}

func (s *Session) logPacketTrace(prefix string) {
	if s.trace == nil {
		return
	}
	if snapshot, ok := s.trace.snapshotAndMarkLogged(); ok {
		s.log.Errorf("%s %s", prefix, snapshot)
	}
}

// clearEntities flushes the entities map and despawns the entities for the client.
func (s *Session) clearEntities() {
	s.entities.Each(func(id int64) bool {
		_ = s.conn.WritePacket(&packet.RemoveActor{EntityUniqueID: id})
		return true
	})

	s.entities.Clear()
}

// clearPlayerList flushes the playerList map and removes all the entries for the client.
func (s *Session) clearPlayerList() {
	var entries = make([]goprotocol.PlayerListEntry, s.playerList.Size())
	s.playerList.Each(func(uid [16]byte) bool {
		entries = append(entries, goprotocol.PlayerListEntry{UUID: uid})
		return true
	})

	_ = s.conn.WritePacket(&packet.PlayerList{ActionType: packet.PlayerListActionRemove, Entries: entries})

	s.playerList.Clear()
}

// clearEffects flushes the effects map and removes all the effects for the client.
func (s *Session) clearEffects() {
	s.effects.Each(func(i int32) bool {
		_ = s.conn.WritePacket(&packet.MobEffect{
			EntityRuntimeID: s.SessionTranslator.OriginalRuntimeID(),
			Operation:       packet.MobEffectRemove,
			EffectType:      i,
		})
		return true
	})

	s.effects.Clear()
}

// clearBossBars clears all the boss bars currently visible the client.
func (s *Session) clearBossBars() {
	s.bossBars.Each(func(b int64) bool {
		_ = s.conn.WritePacket(&packet.BossEvent{
			BossEntityUniqueID: b,
			EventType:          packet.BossEventHide,
		})
		return true
	})

	s.bossBars.Clear()
}

// clearScoreboard clears the current scoreboard visible by the client.
func (s *Session) clearScoreboard() {
	s.scoreboards.Each(func(sb string) bool {
		_ = s.conn.WritePacket(&packet.RemoveObjective{ObjectiveName: sb})
		return true
	})

	s.scoreboards.Clear()
}

func (s *Session) changeDimension(dimension int32, pos mgl32.Vec3) {
	_ = s.conn.WritePacket(&packet.ChangeDimension{
		Dimension: dimension,
		Position:  pos,
	})
	_ = s.conn.WritePacket(&packet.StopSound{StopAll: true})
	_ = s.conn.WritePacket(&packet.PlayerAction{ActionType: goprotocol.PlayerActionDimensionChangeDone})
}
