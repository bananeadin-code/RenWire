package store

import (
	"testing"

	"github.com/bananeadin-code/RenWire/brain/internal/event"
)

func record(seq uint64) PacketRecord {
	return PacketRecord{Sensor: "s", Seq: seq, Packet: event.Packet{Len: 60}}
}

func TestRecentReturnsNewestFirstAndWraps(t *testing.T) {
	s := New(3)
	for i := uint64(0); i < 5; i++ {
		s.AddPacket(record(i))
	}

	got := s.Recent(0)
	wantIDs := []uint64{5, 4, 3}
	if len(got) != len(wantIDs) {
		t.Fatalf("len = %d, want %d", len(got), len(wantIDs))
	}
	for i, id := range wantIDs {
		if got[i].ID != id {
			t.Errorf("got[%d].ID = %d, want %d", i, got[i].ID, id)
		}
	}
}

func TestRecentRespectsLimit(t *testing.T) {
	s := New(10)
	for i := uint64(0); i < 4; i++ {
		s.AddPacket(record(i))
	}

	if got := s.Recent(2); len(got) != 2 || got[0].ID != 4 {
		t.Errorf("unexpected result: %+v", got)
	}
}

func TestObserveEventCountsLostEvents(t *testing.T) {
	s := New(1)
	for _, seq := range []uint64{0, 1, 4, 5} {
		s.ObserveEvent("sensor-01", seq)
	}

	if got := s.Stats().Lost; got != 2 {
		t.Errorf("lost = %d, want 2", got)
	}
}

func TestObserveEventHandlesSensorRestart(t *testing.T) {
	s := New(1)
	for _, seq := range []uint64{0, 1, 2, 0, 1} {
		s.ObserveEvent("sensor-01", seq)
	}

	if got := s.Stats().Lost; got != 0 {
		t.Errorf("lost = %d, want 0", got)
	}
}
