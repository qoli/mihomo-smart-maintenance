package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"localclash/internal/mihomoapi"
)

// This fixture is installed only in a disposable, exact localClash snapshot.
// Its response bytes come from the patched Smart's actual MarshalJSON.
func TestMaintenanceSmartProducerConsumer(t *testing.T) {
	data, err := os.ReadFile(os.Getenv("MIHOMO_SMART_CONSUMER_FIXTURE"))
	if err != nil {
		t.Fatal(err)
	}
	var envelope struct {
		Name  string
		Now   time.Time
		Group json.RawMessage
	}
	if err := json.Unmarshal(data, &envelope); err != nil {
		t.Fatal(err)
	}
	if envelope.Name == "" || envelope.Now.IsZero() || len(envelope.Group) == 0 {
		t.Fatal("missing producer evidence")
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.Path != "/proxies/"+envelope.Name || r.Header.Get("Authorization") != "Bearer contract" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(envelope.Group)
	}))
	defer server.Close()
	client, err := mihomoapi.New(server.URL, "contract")
	if err != nil {
		t.Fatal(err)
	}
	client.HTTPClient = server.Client()
	live := &activeRuntime{client: client}
	got, err := live.smartVideoDegradations(t.Context(), envelope.Name, envelope.Now.Add(-20*time.Minute), envelope.Now)
	if err != nil || len(got) != 2 || !got["active"] || !got["recent"] || got["UDP-only"] {
		t.Fatalf("producer -> consumer = %v, %v", got, err)
	}
	manual, err := live.smartVideoDegradations(t.Context(), envelope.Name, time.Time{}, envelope.Now)
	if err != nil || len(manual) != 1 || !manual["active"] {
		t.Fatalf("consumer cooldown view = %v, %v", manual, err)
	}
}
