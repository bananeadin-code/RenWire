package store

import (
	"sync"
	"time"

	"github.com/bananeadin-code/RenWire/brain/internal/event"
)

type PacketRecord struct {
	ID     uint64    `json:"id"`
	TS     time.Time `json:"ts"`
	Sensor string    `json:"sensor"`
	Seq    uint64    `json:"seq"`
	event.Packet
}

type Stats struct {
	Events       uint64 `json:"events"`
	Packets      uint64 `json:"packets"`
	UnknownTypes uint64 `json:"unknown_types"`
	Invalid      uint64 `json:"invalid"`
	Lost         uint64 `json:"lost"`
}

type Store struct {
	mu       sync.RWMutex
	capacity int
	packets  []PacketRecord
	next     int
	lastSeq  map[string]uint64
	stats    Stats
}

func New(capacity int) *Store {
	if capacity < 1 {
		capacity = 1
	}
	return &Store{
		capacity: capacity,
		packets:  make([]PacketRecord, 0, capacity),
		lastSeq:  make(map[string]uint64),
	}
}

func (s *Store) ObserveEvent(sensor string, seq uint64) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.stats.Events++
	last, seen := s.lastSeq[sensor]
	if seen && seq > last+1 {
		s.stats.Lost += seq - last - 1
	}
	s.lastSeq[sensor] = seq
}

func (s *Store) AddPacket(r PacketRecord) PacketRecord {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.stats.Packets++
	r.ID = s.stats.Packets
	if len(s.packets) < s.capacity {
		s.packets = append(s.packets, r)
	} else {
		s.packets[s.next] = r
	}
	s.next = (s.next + 1) % s.capacity
	return r
}

func (s *Store) RecordUnknownType() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.stats.UnknownTypes++
}

func (s *Store) RecordInvalid() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.stats.Invalid++
}

func (s *Store) Recent(limit int) []PacketRecord {
	s.mu.RLock()
	defer s.mu.RUnlock()

	n := len(s.packets)
	if limit <= 0 || limit > n {
		limit = n
	}
	out := make([]PacketRecord, 0, limit)
	for i := 0; i < limit; i++ {
		idx := (s.next - 1 - i + s.capacity) % s.capacity
		out = append(out, s.packets[idx])
	}
	return out
}

func (s *Store) Stats() Stats {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.stats
}
