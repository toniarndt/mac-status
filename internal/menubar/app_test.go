package menubar

import (
	"testing"

	"github.com/toniarndt/mac-status/internal/llm"
)

// A failed stats read shows unknownStatus, which must keep the LLM column.
func TestWithLLMColumn(t *testing.T) {
	generating := llm.Status{Servers: []llm.Server{{Live: true, Models: []llm.Model{{Generations: []llm.Generation{{Speed: 65}}}}}}}
	tests := []struct {
		name      string
		status    *llm.Status
		wantLabel string
		wantLLM   string
	}{
		{"no reading yet", nil, "", ""},
		{"generating", &generating, "GEN", "65t/s"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			latestLLMStatus.Store(test.status)
			t.Cleanup(func() { latestLLMStatus.Store(nil) })
			got := withLLMColumn(unknownStatus)
			if got.LLMLabel != test.wantLabel || got.LLM != test.wantLLM || got.CPU != "?" {
				t.Errorf("withLLMColumn(unknownStatus) = %+v, want %q, %q and CPU ?", got, test.wantLabel, test.wantLLM)
			}
		})
	}
}
