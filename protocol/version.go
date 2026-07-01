package protocol

import (
	"fmt"
	"strconv"
	"strings"
)

// ID identifies a Bedrock network protocol version.
type ID int32

// Int32 returns the protocol ID as int32.
func (id ID) Int32() int32 {
	return int32(id)
}

// IsZero reports whether the protocol ID is unset.
func (id ID) IsZero() bool {
	return id == 0
}

// ParseID parses a protocol ID from a string.
func ParseID(v string) (ID, error) {
	v = strings.TrimSpace(v)
	if v == "" {
		return 0, fmt.Errorf("empty protocol id")
	}
	id, err := strconv.ParseInt(v, 10, 32)
	if err != nil {
		return 0, fmt.Errorf("parse protocol id %q: %w", v, err)
	}
	return ID(id), nil
}
