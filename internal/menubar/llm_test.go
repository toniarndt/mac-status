package menubar

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/toniarndt/mac-status/internal/llm"
)

func lineText(line footerLine) string {
	texts := make([]string, len(line.Parts))
	for i, part := range line.Parts {
		texts[i] = part.Text
	}
	return strings.Join(texts, " · ")
}

// llmFooterTexts is the footer as text, without tones.
func llmFooterTexts(graph menuGraph) []string {
	var texts []string
	for _, line := range graph.Footer {
		texts = append(texts, lineText(line))
	}
	return texts
}

func TestLLMBarTexts(t *testing.T) {
	server := func(models ...llm.Model) llm.Status {
		return llm.Status{Servers: []llm.Server{{Name: "oMLX", Live: true, Models: models}}}
	}
	tests := []struct {
		name               string
		status             llm.Status
		label, value, tone string
	}{
		{"no server", llm.Status{}, "", "", ""},
		{"no model loaded", server(), "LLM", "–", ""},
		// Without live data a loaded model may be busy, so it must not claim "idle".
		{"no live data", llm.Status{Servers: []llm.Server{{Name: "Ollama", Models: []llm.Model{{Name: "a"}}}}}, "LLM", "on", ""},
		{"idle", server(llm.Model{Name: "a"}), "LLM", "idle", ""},
		{"loading", server(llm.Model{Loading: true}), "LLM", "load", "yellow"},
		{"generating", server(llm.Model{Generations: []llm.Generation{{Speed: 65.4}}}), "GEN", "65t/s", "green"},
		// The first reading of an Ollama request has no speed yet.
		{"generating, speed not measured yet", server(llm.Model{Generations: []llm.Generation{{Tokens: 10}}}), "GEN", "…", "green"},
		// Ollama does not know the prompt size while it reads it: show the tokens done.
		{"prefill size unknown", server(llm.Model{Prefills: []llm.Prefill{{Processed: 1556}}}), "PP", "1.6K", "green"},
		{"prefill wins", server(llm.Model{
			Prefills:    []llm.Prefill{{Processed: 41, Total: 100}},
			Generations: []llm.Generation{{Speed: 65}},
		}), "PP", "41%", "green"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			label, value, tone := llmBarTexts(test.status)
			if label != test.label || value != test.value || tone != test.tone {
				t.Errorf("llmBarTexts() = %q, %q, %q; want %q, %q, %q", label, value, tone, test.label, test.value, test.tone)
			}
		})
	}
}

func TestNewLLMGraph(t *testing.T) {
	t.Run("no server hides the block", func(t *testing.T) {
		graph := newLLMGraph(newHistory(), newHistory(), llm.Status{})
		if len(graph.Series) != 0 || len(graph.Footer) != 0 {
			t.Errorf("graph = %+v, want empty", graph)
		}
	})
	t.Run("busy server", func(t *testing.T) {
		generation := newHistory()
		generation.push(65)
		status := llm.Status{Servers: []llm.Server{{
			Name: "oMLX 0.8.4", Live: true, MemoryUsed: 20 * gibibyte, MemoryLimit: 32 * gibibyte,
			HasTotals: true, CacheEfficiency: 5.7, AvgPrefillSpeed: 6815.7, AvgGenerationSpeed: 65.5,
			PromptTokens: 2_891_739, CompletionTokens: 220_174, CachedTokens: 165_205,
			Models: []llm.Model{
				{Name: "Qwen3.8-27B-oQ4e-mtp-with-a-long-suffix", Size: 16 * gibibyte, Waiting: 2,
					Prefills:    []llm.Prefill{{Processed: 12_300, Total: 30_000, Speed: 6800, ETA: 2.6}},
					Generations: []llm.Generation{{Tokens: 412, Speed: 65}}},
				{Name: "bge-m3", Size: 1 * gibibyte, Idle: 10 * time.Minute},
			},
		}}}
		graph := newLLMGraph(generation, newHistory(), status)
		if graph.Title != "LLM" || headerTexts(graph) != "oMLX 0.8.4" ||
			!slices.Equal(seriesLabels(graph), []string{"Gen 65 t/s", "PP 0 t/s"}) {
			t.Errorf("title, header, labels = %q, %q, %q", graph.Title, headerTexts(graph), seriesLabels(graph))
		}
		var texts []string
		for _, line := range graph.Footer {
			texts = append(texts, lineText(line))
		}
		want := []string{
			"Qwen3.8-27B-oQ4e-mtp-with… · 16.0 GB · busy · 2 queued",
			"  PP · 12K/30K · 6.8K t/s · 3s",
			"  Gen · 412 tok · 65 t/s",
			"bge-m3 · 1.0 GB · idle 10m",
			"Models 20.0/32.0 GB",
			"Cache 5.7% · Ø PP 6.8K t/s · Ø Gen 66 t/s",
			"In 2.9M · Out 220K · Cached 165K tok",
		}
		if !slices.Equal(texts, want) {
			t.Errorf("footer =\n%s\nwant\n%s", strings.Join(texts, "\n"), strings.Join(want, "\n"))
		}
		// Only the label is green, like on every request line.
		for _, line := range graph.Footer[1:3] {
			if line.Parts[0].Tone != "green" || line.Parts[1].Tone != "" {
				t.Errorf("request line %q: tones %q, %q; want green label, grey rest", lineText(line), line.Parts[0].Tone, line.Parts[1].Tone)
			}
		}
		if prefill := graph.Footer[1]; prefill.FillLabel != "41%" || prefill.Fill != 0.41 {
			t.Errorf("prefill bar = %v (%q), want 0.41 (41%%)", prefill.Fill, prefill.FillLabel)
		}
	})
	// Without live data the speeds are always 0, so the plot would stay empty.
	t.Run("server without live data has no speed graph", func(t *testing.T) {
		status := llm.Status{Servers: []llm.Server{{Name: "Ollama", MemoryUsed: 2 * gibibyte,
			Models: []llm.Model{{Name: "llama3.2:1b", Size: 2 * gibibyte, ExpiresIn: 29 * time.Minute}}}}}
		graph := newLLMGraph(newHistory(), newHistory(), status)
		var texts []string
		for _, line := range graph.Footer {
			texts = append(texts, lineText(line))
		}
		want := []string{"llama3.2:1b · 2.0 GB · unload in 29m", "Models 2.0 GB"}
		if len(graph.Series) != 0 || !slices.Equal(texts, want) || headerTexts(graph) != "Ollama" {
			t.Errorf("series = %d, footer = %q, header = %q; want 0, %q, [Ollama]", len(graph.Series), texts, headerTexts(graph), want)
		}
	})
	t.Run("prefill with unknown size has no bar", func(t *testing.T) {
		status := llm.Status{Servers: []llm.Server{{Name: "Ollama", Live: true,
			Models: []llm.Model{{Name: "llama3.2:1b", Prefills: []llm.Prefill{{Processed: 1556, Speed: 812}}}}}}}
		graph := newLLMGraph(newHistory(), newHistory(), status)
		if texts := llmFooterTexts(graph); len(texts) < 2 || texts[1] != "  PP · 1.6K tok · 812 t/s" || graph.Footer[1].Fill != 0 {
			t.Errorf("footer = %q, fill = %v; want line 2 \"  PP · 1.6K tok · 812 t/s\" without bar", texts, graph.Footer[1].Fill)
		}
	})
	// Ollama's speeds need two readings of a request; until then they are 0,
	// which is never true while a model works, so the speed is left out.
	t.Run("unknown speed is left out", func(t *testing.T) {
		status := llm.Status{Servers: []llm.Server{{Name: "Ollama", Live: true, Models: []llm.Model{{Name: "llama3.2:1b",
			Prefills:    []llm.Prefill{{Processed: 10_240}},
			Generations: []llm.Generation{{Tokens: 10}},
		}}}}}
		graph := newLLMGraph(newHistory(), newHistory(), status)
		want := []string{"llama3.2:1b · busy", "  PP · 10K tok", "  Gen · 10 tok"}
		if texts := llmFooterTexts(graph); len(texts) < 3 || !slices.Equal(texts[:3], want) {
			t.Errorf("footer = %q, want it to start with %q", texts, want)
		}
	})
	// Claude Code sessions have no size and no token count while a request runs.
	t.Run("claude code sessions", func(t *testing.T) {
		status := llm.Status{Servers: []llm.Server{{Name: "Claude Code", Live: true, Models: []llm.Model{
			{Name: "app · opus-5-5", Generations: []llm.Generation{{Speed: 100}}},
			{Name: "web · sonnet-5-5", Idle: 3 * time.Minute, LastSpeed: 142, Sessions: 2},
			// The project is cut, not the model.
			{Name: "developer-framework · opus-5-5", Idle: 30 * time.Second, LastSpeed: 60, Sessions: 1},
		}}}}
		graph := newLLMGraph(newHistory(), newHistory(), status)
		want := []string{"app · opus-5-5 · busy", "  Gen · 100 t/s", "web · sonnet-5-5 · 142 t/s · 2 sessions · idle 3m",
			"developer-fram… · opus-5-5 · 60 t/s · idle <1m"}
		if texts := llmFooterTexts(graph); !slices.Equal(texts, want) || headerTexts(graph) != "Claude Code" {
			t.Errorf("footer = %q, header = %q; want %q, Claude Code", texts, headerTexts(graph), want)
		}
	})
	t.Run("no model loaded", func(t *testing.T) {
		graph := newLLMGraph(newHistory(), newHistory(), llm.Status{Servers: []llm.Server{{Name: "Ollama"}}})
		if texts := llmFooterTexts(graph); !slices.Equal(texts, []string{"No model loaded"}) {
			t.Errorf("footer = %q, want [No model loaded]", texts)
		}
	})
	// With several servers each model is listed under its server.
	t.Run("models grouped by server", func(t *testing.T) {
		status := llm.Status{Servers: []llm.Server{
			{Name: "oMLX 0.8.4", Live: true, MemoryUsed: 16 * gibibyte, Models: []llm.Model{{Name: "qwen", Size: 16 * gibibyte}}},
			{Name: "Ollama"},
		}}
		graph := newLLMGraph(newHistory(), newHistory(), status)
		want := []string{"oMLX 0.8.4 · 16.0 GB", "qwen · 16.0 GB", "Ollama", "No model loaded"}
		if texts := llmFooterTexts(graph); !slices.Equal(texts, want) || headerTexts(graph) != "oMLX 0.8.4 · Ollama" {
			t.Errorf("footer = %q, header = %q; want %q, [oMLX 0.8.4 Ollama]", texts, headerTexts(graph), want)
		}
	})
	// Hidden series are stored under the title, so it must not change with the servers.
	t.Run("title stays the same for any server", func(t *testing.T) {
		status := llm.Status{Servers: []llm.Server{{Name: "oMLX 0.9.0", Live: true}, {Name: "Ollama"}}}
		if graph := newLLMGraph(newHistory(), newHistory(), status); graph.Title != "LLM" {
			t.Errorf("title = %q, want LLM", graph.Title)
		}
	})
}
