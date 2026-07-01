package packet

import "github.com/sandertv/gophertunnel/minecraft/protocol"

// RegisterServer is sent by a connection to register itself as a server with the provided address.
type RegisterServer struct {
	// Address is the address of the server in the format ip:port.
	Address string
	// ProtocolID is the explicit Bedrock protocol version of the backend.
	ProtocolID int32
	// GameVersion is the human-readable Bedrock version string.
	GameVersion string
	// DiscoverProtocol enables active backend protocol autodiscovery if ProtocolID is not provided.
	DiscoverProtocol bool
}

// ID ...
func (pk *RegisterServer) ID() uint16 {
	return IDRegisterServer
}

// Marshal ...
func (pk *RegisterServer) Marshal(w *protocol.Writer) {
	w.String(&pk.Address)
	w.Varint32(&pk.ProtocolID)
	w.String(&pk.GameVersion)
	w.Bool(&pk.DiscoverProtocol)
}

// Unmarshal ...
func (pk *RegisterServer) Unmarshal(r *protocol.Reader) {
	r.String(&pk.Address)
	r.Varint32(&pk.ProtocolID)
	r.String(&pk.GameVersion)
	r.Bool(&pk.DiscoverProtocol)
}
