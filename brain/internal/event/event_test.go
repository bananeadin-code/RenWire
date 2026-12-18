package event

import (
	"errors"
	"testing"
	"time"
)

const contractExample = `{"v":1,"type":"packet","ts":"2026-12-15T21:47:03.123456Z","sensor":"sensor-01","seq":42,"data":{"len":74,"caplen":74,"linktype":1,"head":"00155d01020300155d0405060800450000"}}`

func TestDecodeContractExample(t *testing.T) {
	env, err := Decode([]byte(contractExample))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantTS := time.Date(2026, 12, 15, 21, 47, 3, 123456000, time.UTC)
	if !env.TS.Equal(wantTS) {
		t.Errorf("ts = %v, want %v", env.TS, wantTS)
	}
	if env.Type != TypePacket || env.Sensor != "sensor-01" || env.Seq != 42 {
		t.Errorf("unexpected envelope: %+v", env)
	}

	p, err := env.Packet()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p.Len != 74 || p.CapLen != 74 || p.LinkType != 1 {
		t.Errorf("unexpected packet: %+v", p)
	}
}

func TestDecodeErrors(t *testing.T) {
	tests := []struct {
		name    string
		line    string
		wantErr error
	}{
		{"invalid json", `{"v":1,`, nil},
		{"unsupported version", `{"v":2,"type":"packet","ts":"2026-12-15T21:47:03Z","sensor":"s","seq":0,"data":{}}`, ErrUnsupportedVersion},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Decode([]byte(tt.line))
			if err == nil {
				t.Fatal("expected an error, got nil")
			}
			if tt.wantErr != nil && !errors.Is(err, tt.wantErr) {
				t.Errorf("error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestDecodeIgnoresUnknownFieldsAndTypes(t *testing.T) {
	line := `{"v":1,"type":"credential_leak","ts":"2026-12-15T21:47:03Z","sensor":"s","seq":7,"extra":true,"data":{"anything":1}}`

	env, err := Decode([]byte(line))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if env.Type != "credential_leak" {
		t.Errorf("type = %q, want credential_leak", env.Type)
	}
}
