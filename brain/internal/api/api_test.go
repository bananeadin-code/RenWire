package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/bananeadin-code/RenWire/brain/internal/store"
)

func newTestHandler(t *testing.T) http.Handler {
	t.Helper()

	st := store.New(10)
	for i := uint64(0); i < 3; i++ {
		st.AddPacket(store.PacketRecord{Sensor: "s", Seq: i})
	}
	return New(st)
}

func serve(h http.Handler, method, target string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, target, nil))
	return rec
}

func TestHealth(t *testing.T) {
	rec := serve(newTestHandler(t), http.MethodGet, "/api/health")
	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
	}
}

func TestPacketsRespectsLimit(t *testing.T) {
	rec := serve(newTestHandler(t), http.MethodGet, "/api/packets?limit=2")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	var body packetsResponse
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(body.Packets) != 2 || body.Packets[0].ID != 3 {
		t.Errorf("unexpected packets: %+v", body.Packets)
	}
}

func TestPacketsRejectsInvalidLimit(t *testing.T) {
	for _, limit := range []string{"abc", "0", "-5"} {
		t.Run(limit, func(t *testing.T) {
			rec := serve(newTestHandler(t), http.MethodGet, "/api/packets?limit="+limit)
			if rec.Code != http.StatusBadRequest {
				t.Errorf("status = %d, want %d", rec.Code, http.StatusBadRequest)
			}
		})
	}
}

func TestRejectsWrongMethod(t *testing.T) {
	rec := serve(newTestHandler(t), http.MethodPost, "/api/packets")
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
	}
}
