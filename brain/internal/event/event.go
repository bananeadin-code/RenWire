package event

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

const ContractVersion = 1

const TypePacket = "packet"

var ErrUnsupportedVersion = errors.New("unsupported contract version")

type Envelope struct {
	V      int             `json:"v"`
	Type   string          `json:"type"`
	TS     time.Time       `json:"ts"`
	Sensor string          `json:"sensor"`
	Seq    uint64          `json:"seq"`
	Data   json.RawMessage `json:"data"`
}

type Packet struct {
	Len      uint32 `json:"len"`
	CapLen   uint32 `json:"caplen"`
	LinkType uint32 `json:"linktype"`
	Head     string `json:"head"`
}

func Decode(line []byte) (Envelope, error) {
	var env Envelope
	if err := json.Unmarshal(line, &env); err != nil {
		return Envelope{}, fmt.Errorf("decode envelope: %w", err)
	}
	if env.V != ContractVersion {
		return Envelope{}, fmt.Errorf("%w: %d", ErrUnsupportedVersion, env.V)
	}
	return env, nil
}

func (e Envelope) Packet() (Packet, error) {
	var p Packet
	if err := json.Unmarshal(e.Data, &p); err != nil {
		return Packet{}, fmt.Errorf("decode packet data: %w", err)
	}
	return p, nil
}
