package protocol

import "fmt"

// CandidateIDsDescending returns the supported protocol IDs from newest to oldest.
func (c *Chain) CandidateIDsDescending() []ID {
	ids := make([]ID, 0, len(c.ids))
	for i := len(c.ids) - 1; i >= 0; i-- {
		ids = append(ids, ID(c.ids[i]))
	}
	return ids
}

// ResolveProtocol resolves explicit backend metadata into a protocol ID.
func (c *Chain) ResolveProtocol(protocolID ID, gameVersion string) (ID, error) {
	if !protocolID.IsZero() {
		if _, ok := c.protos[protocolID.Int32()]; !ok {
			return 0, fmt.Errorf("unsupported protocol id %d", protocolID)
		}
		return protocolID, nil
	}
	if gameVersion != "" {
		id, ok := c.Resolve(gameVersion)
		if !ok {
			return 0, fmt.Errorf("unsupported game version %q", gameVersion)
		}
		return id, nil
	}
	return 0, nil
}
