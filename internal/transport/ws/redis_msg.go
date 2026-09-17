package ws

import (
	"encoding/binary"
	"errors"
)

// Format: [4 bytes: len(instanceID)] [instanceID bytes] [data bytes]
// Không dùng JSON để tránh overhead trên hot path.

func encodeRedisMsg(instanceID string, data []byte) []byte {
	idBytes := []byte(instanceID)
	buf := make([]byte, 4+len(idBytes)+len(data))
	binary.BigEndian.PutUint32(buf[:4], uint32(len(idBytes)))
	copy(buf[4:], idBytes)
	copy(buf[4+len(idBytes):], data)
	return buf
}

func decodeRedisMsg(b []byte) (instanceID string, data []byte, err error) {
	if len(b) < 4 {
		return "", nil, errors.New("too short")
	}
	idLen := int(binary.BigEndian.Uint32(b[:4]))
	if len(b) < 4+idLen {
		return "", nil, errors.New("truncated instanceID")
	}
	instanceID = string(b[4 : 4+idLen])
	data = b[4+idLen:]
	return instanceID, data, nil
}
