package server

import (
	"sync"

	portalprotocol "github.com/paroxity/portal/protocol"
	"go.uber.org/atomic"
)

// Server represents a server connected to the proxy which players can join and play on.
type Server struct {
	name    string
	address string

	discoverProtocol    bool
	configuredProtocol  portalprotocol.ID
	configuredVersion   string
	detectedProtocolMu  sync.RWMutex
	detectedProtocol    portalprotocol.ID

	playerCount atomic.Int64
}

// New creates a new Server with the provided name, address, and protocol metadata.
func New(name, address string, configuredProtocol portalprotocol.ID, configuredVersion string, discoverProtocol bool) *Server {
	s := &Server{
		name:               name,
		address:            address,
		discoverProtocol:   discoverProtocol,
		configuredProtocol: configuredProtocol,
		configuredVersion:  configuredVersion,
	}

	return s
}

// Name returns the name the server was registered with.
func (s *Server) Name() string {
	return s.name
}

// Address returns the IP address the server was registered with. This should also contain the port separated
// by a colon. E.g. "127.0.0.1:19132".
func (s *Server) Address() string {
	return s.address
}

// ConfiguredProtocol returns the explicitly configured backend protocol ID.
func (s *Server) ConfiguredProtocol() portalprotocol.ID {
	return s.configuredProtocol
}

// ConfiguredVersion returns the configured human-readable version string, if any.
func (s *Server) ConfiguredVersion() string {
	return s.configuredVersion
}

// DiscoverProtocol reports whether the server may use protocol autodiscovery.
func (s *Server) DiscoverProtocol() bool {
	return s.discoverProtocol
}

// DetectedProtocol returns the last successfully detected protocol ID.
func (s *Server) DetectedProtocol() portalprotocol.ID {
	s.detectedProtocolMu.RLock()
	defer s.detectedProtocolMu.RUnlock()
	return s.detectedProtocol
}

// SetDetectedProtocol updates the cached detected backend protocol ID.
func (s *Server) SetDetectedProtocol(id portalprotocol.ID) {
	s.detectedProtocolMu.Lock()
	s.detectedProtocol = id
	s.detectedProtocolMu.Unlock()
}

// EffectiveProtocol returns the configured protocol if present, otherwise the detected one.
func (s *Server) EffectiveProtocol() portalprotocol.ID {
	if !s.configuredProtocol.IsZero() {
		return s.configuredProtocol
	}
	return s.DetectedProtocol()
}

// IncrementPlayerCount increments the player count of the server.
func (s *Server) IncrementPlayerCount() {
	s.playerCount.Add(1)
}

// DecrementPlayerCount decreases the player count of the server.
func (s *Server) DecrementPlayerCount() {
	s.playerCount.Sub(1)
}

// PlayerCount returns the player count of the server controlled by the IncrementPlayerCount and
// DecrementPlayerCount functions above.
func (s *Server) PlayerCount() int {
	return int(s.playerCount.Load())
}
