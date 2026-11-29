package llm

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"
)

// ollama reads an Ollama server. Its API lists the loaded models (/api/ps)
// but has no live request or speed data, so its models never show as busy.
type ollama struct {
	client  *http.Client
	baseURL string
}

func newOllama() *ollama {
	return &ollama{client: &http.Client{}, baseURL: ollamaBaseURL(os.Getenv("OLLAMA_HOST"))}
}

// ollamaBaseURL turns OLLAMA_HOST ("", "0.0.0.0", "host:port", "http://host:port")
// into the URL to poll; a wildcard address is reached over loopback.
func ollamaBaseURL(host string) string {
	host = strings.TrimSuffix(strings.TrimSpace(host), "/")
	if host == "" {
		return "http://127.0.0.1:11434"
	}
	scheme := "http://"
	if before, after, ok := strings.Cut(host, "://"); ok {
		scheme, host = before+"://", after
	}
	if !strings.Contains(host, ":") {
		host += ":11434"
	}
	if strings.HasPrefix(host, "0.0.0.0:") {
		host = "127.0.0.1" + strings.TrimPrefix(host, "0.0.0.0")
	}
	return scheme + host
}

type ollamaProcesses struct {
	Models []struct {
		Name      string    `json:"name"`
		Size      uint64    `json:"size"`
		SizeVRAM  uint64    `json:"size_vram"`
		ExpiresAt time.Time `json:"expires_at"`
	} `json:"models"`
}

func (o *ollama) read(ctx context.Context) (Server, error) {
	var processes ollamaProcesses
	if err := getJSON(ctx, o.client, o.baseURL+"/api/ps", "", &processes); err != nil {
		return Server{}, fmt.Errorf("Ollama: %w", err)
	}
	return ollamaServer(processes, time.Now()), nil
}

func ollamaServer(processes ollamaProcesses, now time.Time) Server {
	server := Server{Name: "Ollama"}
	for _, m := range processes.Models {
		model := Model{Name: m.Name, Size: m.Size}
		// Models kept loaded forever report an expiry far in the future.
		if left := m.ExpiresAt.Sub(now); left > 0 && left < 365*24*time.Hour {
			model.ExpiresIn = left
		}
		server.MemoryUsed += m.Size
		server.Models = append(server.Models, model)
	}
	return server
}
