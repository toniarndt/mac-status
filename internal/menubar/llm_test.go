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

func TestFormatCount(t *testing.T) {
	tests := map[float64]string{0: "0", 412: "412", 999.4: "999", 999.5: "1.0K", 6815.7: "6.8K", 30_100: "30K", 2_891_739: "2.9M"}
	for value, want := range tests {
		if got := formatCount(value); got != want {
			t.Errorf("formatCount(%v) = %q, want %q", value, got, want)
		}
	}
}

func TestLLMBarTexts(t *testing.T) {
	server := func(models ...llm.Model) llm.Status {
		return llm.Status{Servers: []llm.Server{{Name: "oMLX", Models: models}}}
	}
	tests := []struct {
		name               string
		status             llm.Status
		label, value, tone string
	}{
		{"no server", llm.Status{}, "", "", ""},
		{"idle", server(llm.Model{Name: "a"}), "LLM", "idle", ""},
		{"loading", server(llm.Model{Loading: true}), "LLM", "load", "yellow"},
		{"generating", server(llm.Model{Generations: []llm.Generation{{Speed: 65.4}}}), "GEN", "65t/s", "green"},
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
			Name: "oMLX 0.8.4", MemoryUsed: 20 * gibibyte, MemoryLimit: 32 * gibibyte,
			HasTotals: true, CacheEfficiency: 5.7, AvgPrefillSpeed: 6815.7, AvgGenerationSpeed: 65.5,
			PromptTokens: 2_891_739, CompletionTokens: 220_174, CachedTokens: 165_205,
			Models: []llm.Model{
				{Name: "Qwen3.8-27B-oQ4e-mtp-with-a-long-suffix", Size: 16 * gibibyte, Waiting: 2,
					Prefills:    []llm.Prefill{{Processed: 12_300, Total: 30_000, Speed: 6800, ETA: 2.6}},
					Generations: []llm.Generation{{Tokens: 412, Speed: 65, PromptTokens: 3000}}},
				{Name: "bge-m3", Size: 1 * gibibyte, Idle: 10 * time.Minute},
			},
		}}}
		graph := newLLMGraph(generation, newHistory(), status)
		if graph.Title != "oMLX 0.8.4" || !slices.Equal(seriesLabels(graph), []string{"Gen 65 t/s", "PP 0 t/s"}) {
			t.Errorf("title, labels = %q, %q", graph.Title, seriesLabels(graph))
		}
		var texts []string
		for _, line := range graph.Footer {
			texts = append(texts, lineText(line))
		}
		want := []string{
			"Qwen3.8-27B-oQ4e-mtp-with… · 16.0 GB · busy · 2 queued",
			"  PP 12K/30K · 6.8K t/s · 3s",
			"  Gen 412 tok · 65 t/s · ctx 3.0K",
			"bge-m3 · 1.0 GB · idle 10m",
			"Models 20.0/32.0 GB",
			"Cache 5.7% · Ø PP 6.8K t/s · Ø Gen 66 t/s",
			"In 2.9M · Out 220K · Cached 165K tok",
		}
		if !slices.Equal(texts, want) {
			t.Errorf("footer =\n%s\nwant\n%s", strings.Join(texts, "\n"), strings.Join(want, "\n"))
		}
		if prefill := graph.Footer[1]; prefill.FillLabel != "41%" || prefill.Fill != 0.41 {
			t.Errorf("prefill bar = %v (%q), want 0.41 (41%%)", prefill.Fill, prefill.FillLabel)
		}
	})
}
