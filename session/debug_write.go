package session

import (
	"fmt"

	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

func (s *Session) writeClientPacket(pk packet.Packet) error {
	if s.trace != nil {
		s.trace.recordClientWrite(pk)
	}
	if err := s.Conn().WritePacket(pk); err != nil {
		s.log.Errorf("[S→C] failed to write packet to client: %v (%s)", err, packetTraceSummary(pk))
		s.logPacketTrace("[S→C] write failure.")
		s.Close()
		return fmt.Errorf("write packet to client: %w", err)
	}
	return nil
}

func (s *Session) writeBackendPacket(pk packet.Packet) error {
	if s.trace != nil {
		s.trace.recordBackendWrite(pk)
	}
	if err := s.ServerConn().WritePacket(pk); err != nil {
		s.log.Errorf("[C→S] failed to write packet to backend: %v (%s)", err, packetTraceSummary(pk))
		s.logPacketTrace("[C→S] write failure.")
		s.Close()
		return fmt.Errorf("write packet to backend: %w", err)
	}
	return nil
}
