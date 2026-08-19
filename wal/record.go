package wal

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
)

// Magic prefixes every frame so a partially written or truncated journal
// can be detected at replay time without trusting a garbage tail.
const Magic uint32 = 0x57483534 // "WH54"

// HeaderLen is the fixed size of the length-prefixed frame header.
const HeaderLen = 8

// Record is one durable intent. Op names the operation ("register" or
// "emit"); Body is the JSON of the corresponding domain value; Seq is the
// monotonic journal position; Stamp is the Beijing-time emit moment.
type Record struct {
	Op    string          `json:"op"`
	Seq   uint64          `json:"seq"`
	Body  json.RawMessage `json:"body"`
	Stamp string          `json:"stamp"`
}

// Encode frames rec as [Magic][len][json payload]. The length prefix lets
// replay skip a corrupt tail without scanning for delimiters.
func Encode(rec Record) ([]byte, error) {
	payload, err := json.Marshal(rec)
	if err != nil {
		return nil, err
	}
	buf := make([]byte, HeaderLen+len(payload))
	binary.BigEndian.PutUint32(buf[0:4], Magic)
	binary.BigEndian.PutUint32(buf[4:8], uint32(len(payload)))
	copy(buf[HeaderLen:], payload)
	return buf, nil
}

// Decode parses a single framed record. It checks the magic and that the
// declared length matches the frame, so a torn write is rejected rather
// than silently truncated.
func Decode(frame []byte) (Record, error) {
	if len(frame) < HeaderLen {
		return Record{}, fmt.Errorf("short frame")
	}
	if binary.BigEndian.Uint32(frame[0:4]) != Magic {
		return Record{}, fmt.Errorf("bad magic")
	}
	n := binary.BigEndian.Uint32(frame[4:8])
	if int(n) != len(frame)-HeaderLen {
		return Record{}, fmt.Errorf("length mismatch")
	}
	var rec Record
	if err := json.Unmarshal(frame[HeaderLen:], &rec); err != nil {
		return Record{}, err
	}
	return rec, nil
}

// Op constants pinned in one place so the engine and replay agree on the
// exact string written to the journal.
const (
	OpRegister = "register"
	OpEmit     = "emit"
)
