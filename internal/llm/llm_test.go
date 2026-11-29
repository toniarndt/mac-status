package llm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Trimmed from a real oMLX 0.8.4 response while a request was prefilling.
const omlxActivityJSON = `{"active_models": {"models": [
	{"id": "Qwen3.8-27B", "actual_size": 17613889360, "estimated_size": 18393304412,
	 "is_loading": false, "waiting_requests": 1, "idle_seconds": 0.0, "ttl_remaining_seconds": null,
	 "prefilling": [{"request_id": "a", "processed": 500, "total": 1000, "speed": 6800.5, "eta": 0.1,
	                 "phase": "prefill", "prompt_tokens": 3000, "cached_tokens": 2000}],
	 "generating": [{"request_id": "b", "generated_tokens": 412, "tokens_per_second": 65.2, "prompt_tokens": 3000},
	                {"request_id": "c", "generated_tokens": 1, "tokens_per_second": null, "prompt_tokens": 10}]},
	{"id": "bge-m3", "actual_size": 0, "estimated_size": 1192331919, "is_loading": false,
	 "waiting_requests": 0, "idle_seconds": 606.1, "ttl_remaining_seconds": 120,
	 "prefilling": [], "generating": []}
]}}`

const omlxStatusJSON = `{"version": "0.8.4", "model_memory_used": 19585636331, "model_memory_max": 33285996544,
	"total_prompt_tokens": 2891739, "total_completion_tokens": 220174, "total_cached_tokens": 165205,
	"cache_efficiency": 5.7, "avg_prefill_tps": 6815.7, "avg_generation_tps": 65.5}`

func TestOMLXRead(t *testing.T) {
	const key = "test-key"
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+key {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		switch r.URL.Path {
		case "/api/status":
			fmt.Fprint(w, omlxStatusJSON)
		case "/admin/api/activity":
			fmt.Fprint(w, omlxActivityJSON)
		default:
			http.NotFound(w, r)
		}
	}))
	defer backend.Close()
	address, _ := url.Parse(backend.URL)
	var port int
	fmt.Sscanf(address.Port(), "%d", &port)
	settings := filepath.Join(t.TempDir(), "settings.json")
	data, _ := json.Marshal(map[string]any{"server": map[string]any{"port": port}, "auth": map[string]any{"api_key": key}})
	if err := os.WriteFile(settings, data, 0o600); err != nil {
		t.Fatal(err)
	}

	o := &omlx{client: backend.Client(), settingsPath: func() string { return settings }}
	server, err := o.read(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if server.Name != "oMLX 0.8.4" || !server.HasTotals || server.CacheEfficiency != 5.7 || server.MemoryLimit != 33285996544 {
		t.Errorf("server = %+v", server)
	}
	if len(server.Models) != 2 {
		t.Fatalf("models = %d, want 2", len(server.Models))
	}
	busy := server.Models[0]
	if busy.Waiting != 1 || busy.Idle != 0 || len(busy.Generations) != 2 || busy.Generations[1].Speed != 0 {
		t.Errorf("busy model = %+v", busy)
	}
	// 2000 cached + half of the 1000 uncached tokens, out of 3000.
	if p := busy.Prefills[0]; p.Processed != 2500 || p.Total != 3000 || p.Speed != 6800.5 {
		t.Errorf("prefill = %+v, want 2500/3000", p)
	}
	idle := server.Models[1]
	if idle.Size != 1192331919 || idle.Idle.Round(time.Second) != 606*time.Second || idle.ExpiresIn != 2*time.Minute {
		t.Errorf("idle model = %+v", idle)
	}

	t.Run("wrong key", func(t *testing.T) {
		data, _ := json.Marshal(map[string]any{"server": map[string]any{"port": port}, "auth": map[string]any{"api_key": "wrong"}})
		os.WriteFile(settings, data, 0o600)
		if _, err := o.read(context.Background()); err == nil || notRunning(err) {
			t.Errorf("err = %v, want a logged HTTP error", err)
		}
	})
	t.Run("not installed", func(t *testing.T) {
		missing := &omlx{client: backend.Client(), settingsPath: func() string { return filepath.Join(t.TempDir(), "none.json") }}
		if _, err := missing.read(context.Background()); !errors.Is(err, errNotInstalled) {
			t.Errorf("err = %v, want errNotInstalled", err)
		}
	})
}

func TestNotRunning(t *testing.T) {
	// A port nobody listens on: closed right after it was picked.
	listener := httptest.NewServer(http.NotFoundHandler())
	address := listener.URL
	listener.Close()
	err := getJSON(context.Background(), http.DefaultClient, address, "", &struct{}{})
	if !notRunning(err) {
		t.Errorf("notRunning(%v) = false, want true", err)
	}
}

func TestOllamaBaseURL(t *testing.T) {
	tests := map[string]string{
		"":                       "http://127.0.0.1:11434",
		"0.0.0.0":                "http://127.0.0.1:11434",
		"0.0.0.0:9999":           "http://127.0.0.1:9999",
		"localhost:8080":         "http://localhost:8080",
		"https://box.lan:11434/": "https://box.lan:11434",
	}
	for host, want := range tests {
		if got := ollamaBaseURL(host); got != want {
			t.Errorf("ollamaBaseURL(%q) = %q, want %q", host, got, want)
		}
	}
}

func TestOllamaServer(t *testing.T) {
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	var processes ollamaProcesses
	err := json.Unmarshal([]byte(`{"models": [
		{"name": "llama3:8b", "size": 6000000000, "size_vram": 6000000000, "expires_at": "2026-11-29T12:04:00Z"},
		{"name": "qwen:7b", "size": 5000000000, "expires_at": "2318-01-01T00:00:00Z"}]}`), &processes)
	if err != nil {
		t.Fatal(err)
	}
	server := ollamaServer(processes, now)
	if server.MemoryUsed != 11_000_000_000 || len(server.Models) != 2 {
		t.Fatalf("server = %+v", server)
	}
	if server.Models[0].ExpiresIn != 4*time.Minute || server.Models[1].ExpiresIn != 0 {
		t.Errorf("expiry = %v, %v; want 4m, 0 (kept forever)", server.Models[0].ExpiresIn, server.Models[1].ExpiresIn)
	}
}

func TestStatusAggregates(t *testing.T) {
	status := Status{Servers: []Server{{Models: []Model{
		{Prefills: []Prefill{{Processed: 100, Total: 400, Speed: 1000}}},
		{Prefills: []Prefill{{Processed: 100, Total: 100, Speed: 500}}, Generations: []Generation{{Speed: 40}, {Speed: 20}}},
	}}}}
	if got := status.PrefillSpeed(); got != 1500 {
		t.Errorf("PrefillSpeed() = %v, want 1500", got)
	}
	if got := status.GenerationSpeed(); got != 60 {
		t.Errorf("GenerationSpeed() = %v, want 60", got)
	}
	if progress, ok := status.PrefillProgress(); !ok || progress != 0.4 {
		t.Errorf("PrefillProgress() = %v, %v; want 0.4, true", progress, ok)
	}
	if _, ok := (Status{}).PrefillProgress(); ok {
		t.Error("PrefillProgress() of an idle status reports progress")
	}
}
