package menubar

import (
	"slices"
	"testing"

	"github.com/toniarndt/mac-status/internal/llm"
)

// A failed stats read shows unknownStatus, which must keep the LLM column.
func TestWithLLMColumn(t *testing.T) {
	generating := llm.Status{Servers: []llm.Server{{Live: true, Models: []llm.Model{{Name: "Qwen3.8-27B-oQ4e-mtp", Generations: []llm.Generation{{Speed: 65}}}}}}}
	tests := []struct {
		name   string
		status *llm.Status
		want   []string
	}{
		{"no reading yet", nil, []string{}},
		{"generating", &generating, []string{"Qwen3.8-27B/GEN 0 65t/s/green"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			latestLLMStatus.Store(test.status)
			t.Cleanup(func() { latestLLMStatus.Store(nil) })
			got := withLLMColumn(unknownStatus)
			if columns := columnTexts(got.LLM); !slices.Equal(columns, test.want) || got.CPU != "?" {
				t.Errorf("withLLMColumn(unknownStatus) = %+v, want %q and CPU ?", got, test.want)
			}
		})
	}
}
