package ingest

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/bananeadin-code/RenWire/brain/internal/store"
)

func newTestServer(t *testing.T) (*store.Store, string) {
	t.Helper()

	st := store.New(100)
	srv := New(st, slog.New(slog.NewTextHandler(io.Discard, nil)))

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	go srv.Serve(ctx, ln)

	return st, ln.Addr().String()
}

func waitFor(t *testing.T, cond func() bool) {
	t.Helper()

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("condition not met before deadline")
}

func TestServeIngestsEvents(t *testing.T) {
	st, addr := newTestServer(t)

	conn, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer conn.Close()

	lines := strings.Join([]string{
		`{"v":1,"type":"packet","ts":"2026-12-15T21:47:03Z","sensor":"s","seq":0,"data":{"len":60,"caplen":60,"linktype":1,"head":"00"}}`,
		`{"v":1,"type":"credential_leak","ts":"2026-12-15T21:47:03Z","sensor":"s","seq":1,"data":{}}`,
		`not json`,
	}, "\n") + "\n"

	if _, err := conn.Write([]byte(lines)); err != nil {
		t.Fatalf("write: %v", err)
	}

	waitFor(t, func() bool { return st.Stats().Invalid == 1 })

	stats := st.Stats()
	if stats.Events != 2 || stats.Packets != 1 || stats.UnknownTypes != 1 || stats.Lost != 0 {
		t.Errorf("unexpected stats: %+v", stats)
	}
}

func TestServeClosesConnectionOnOversizedLine(t *testing.T) {
	_, addr := newTestServer(t)

	conn, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer conn.Close()

	_, _ = conn.Write(bytes.Repeat([]byte("a"), maxLineBytes+1))

	if err := conn.SetReadDeadline(time.Now().Add(2 * time.Second)); err != nil {
		t.Fatalf("set deadline: %v", err)
	}

	_, err = conn.Read(make([]byte, 1))
	if err == nil {
		t.Fatal("expected the server to close the connection")
	}

	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		t.Fatal("connection was not closed by the server")
	}
}
