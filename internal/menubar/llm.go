package menubar

import (
	"fmt"
	"strings"
	"time"

	"github.com/toniarndt/mac-status/internal/llm"
)

// minTokenPeak keeps a few tokens per second from filling the LLM graph.
const minTokenPeak = 20

// maxModelNameLength keeps model lines short enough to stay legible in the menu.
const maxModelNameLength = 26

// maxRequestLines limits the request lines per model, so a busy batch does not
// make the menu taller than the screen.
const maxRequestLines = 4

// llmBarTexts is the menu bar column: "PP/41%" while a prompt is processed,
// "GEN/65t/s" while tokens are generated, "LLM/idle" otherwise. Without a
// running server the column is left out.
func llmBarTexts(status llm.Status) (label, value, tone string) {
	if len(status.Servers) == 0 {
		return "", "", ""
	}
	// Prefill goes first: it is what keeps the reply from starting.
	if progress, ok := status.PrefillProgress(); ok {
		return "PP", formatPercent(progress * 100), "green"
	}
	if status.Generating() {
		return "GEN", formatCount(status.GenerationSpeed()) + "t/s", "green"
	}
	if status.Loading() {
		return "LLM", "load", "yellow"
	}
	return "LLM", "idle", ""
}

// tokenSeries labels a token rate like "Gen 65 t/s".
func tokenSeries(name string, values history) graphSeries {
	peak := float64(minTokenPeak)
	for _, value := range values.values {
		peak = max(peak, value)
	}
	return graphSeries{
		Name:      name,
		Label:     name + " " + formatCount(values.latest()) + " t/s",
		Values:    values.values,
		Peak:      peak,
		PeakLabel: formatCount(peak) + " t/s",
	}
}

// newLLMGraph shows generation and prefill speed over time, then one line per
// loaded model with its live requests below it, the model memory and the
// session totals. Without a running server the block is empty and hidden.
func newLLMGraph(generation, prefill history, status llm.Status) menuGraph {
	if len(status.Servers) == 0 {
		return menuGraph{Title: "LLM"}
	}
	names := make([]string, len(status.Servers))
	for i, server := range status.Servers {
		names[i] = server.Name
	}
	graph := menuGraph{
		Title:  strings.Join(names, " + "),
		Series: []graphSeries{tokenSeries("Gen", generation), tokenSeries("PP", prefill)},
	}
	for _, server := range status.Servers {
		for _, model := range server.Models {
			graph.Footer = append(graph.Footer, modelLines(model)...)
		}
	}
	if len(status.Models()) == 0 {
		graph.Footer = append(graph.Footer, plainLine("No model loaded"))
	}
	for _, server := range status.Servers {
		if line, ok := llmMemoryLine(server, len(status.Servers) > 1); ok {
			graph.Footer = append(graph.Footer, line)
		}
		if server.HasTotals {
			graph.Footer = append(graph.Footer, totalsLines(server)...)
		}
	}
	return graph
}

// modelLines: "Qwen3.8-27B-oQ4e · 16.4 GB · idle 10m", then one line per
// request: prefill with a progress bar, or generation with its speed.
func modelLines(model llm.Model) []footerLine {
	head := plainLine(shortName(model.Name), formatGB(model.Size))
	switch {
	case model.Loading:
		head.Parts = append(head.Parts, footerPart{Text: "loading", Tone: "yellow"})
	case model.Busy():
		head.Parts = append(head.Parts, footerPart{Text: "busy", Tone: "green"})
	case model.Idle >= time.Minute:
		head.Parts = append(head.Parts, footerPart{Text: "idle " + formatUptime(model.Idle)})
	case model.Idle > 0:
		head.Parts = append(head.Parts, footerPart{Text: "idle <1m"})
	}
	if model.Waiting > 0 {
		head.Parts = append(head.Parts, footerPart{Text: fmt.Sprintf("%d queued", model.Waiting), Tone: "orange"})
	}
	if model.ExpiresIn > 0 && !model.Busy() {
		head.Parts = append(head.Parts, footerPart{Text: "unload in " + formatUptime(max(model.ExpiresIn, time.Minute))})
	}
	lines := []footerLine{head}
	requests := 0
	for _, prefill := range model.Prefills {
		if requests == maxRequestLines {
			break
		}
		lines = append(lines, prefillLine(prefill))
		requests++
	}
	for _, generation := range model.Generations {
		if requests == maxRequestLines {
			break
		}
		lines = append(lines, generationLine(generation))
		requests++
	}
	if hidden := len(model.Prefills) + len(model.Generations) - requests; hidden > 0 {
		lines = append(lines, plainLine(fmt.Sprintf("  + %d more", hidden)))
	}
	return lines
}

// prefillLine: "  PP 12K/30K · 6.8K t/s · 3s" with a progress bar and "41%".
func prefillLine(prefill llm.Prefill) footerLine {
	line := plainLine(
		fmt.Sprintf("  PP %s/%s", formatCount(float64(prefill.Processed)), formatCount(float64(prefill.Total))),
		formatCount(prefill.Speed)+" t/s",
	)
	if prefill.ETA > 0 {
		line.Parts = append(line.Parts, footerPart{Text: formatSeconds(prefill.ETA)})
	}
	line.Parts[0].Tone = "green"
	// A zero fill hides the bar, so a just-started prefill shows an empty sliver.
	line.Fill = max(prefill.Progress(), 0.001)
	line.FillLabel = formatPercent(prefill.Progress() * 100)
	return line
}

// generationLine: "  Gen 412 tok · 65 t/s · ctx 30K".
func generationLine(generation llm.Generation) footerLine {
	line := plainLine(
		fmt.Sprintf("  Gen %s tok", formatCount(float64(generation.Tokens))),
		formatCount(generation.Speed)+" t/s",
	)
	if generation.PromptTokens > 0 {
		line.Parts = append(line.Parts, footerPart{Text: "ctx " + formatCount(float64(generation.PromptTokens))})
	}
	line.Parts[0].Tone = "green"
	return line
}

// llmMemoryLine: "Models 19.6/31.0 GB" with a fill bar when the server has a
// limit, "Models 19.6 GB" otherwise; prefixed with the server when there are several.
func llmMemoryLine(server llm.Server, named bool) (footerLine, bool) {
	if server.MemoryUsed == 0 {
		return footerLine{}, false
	}
	label := "Models"
	if named {
		label = server.Name
	}
	if server.MemoryLimit == 0 {
		return plainLine(label + " " + formatGB(server.MemoryUsed)), true
	}
	line := plainLine(label + " " + formatAmount(server.MemoryUsed, server.MemoryLimit, gibibyte))
	line.Fill = float64(server.MemoryUsed) / float64(server.MemoryLimit)
	line.FillLabel = formatPercent(min(line.Fill, 1) * 100)
	return line, true
}

// totalsLines: "Cache 5.7% · Ø PP 6.8K t/s · Ø Gen 66 t/s" and
// "In 2.9M · Out 220K · Cached 165K tok" for the server session.
func totalsLines(server llm.Server) []footerLine {
	return []footerLine{
		plainLine(
			fmt.Sprintf("Cache %.1f%%", server.CacheEfficiency),
			"Ø PP "+formatCount(server.AvgPrefillSpeed)+" t/s",
			"Ø Gen "+formatCount(server.AvgGenerationSpeed)+" t/s",
		),
		plainLine(
			"In "+formatCount(float64(server.PromptTokens)),
			"Out "+formatCount(float64(server.CompletionTokens)),
			"Cached "+formatCount(float64(server.CachedTokens))+" tok",
		),
	}
}

// shortName cuts long model names with an ellipsis.
func shortName(name string) string {
	runes := []rune(name)
	if len(runes) <= maxModelNameLength {
		return name
	}
	return string(runes[:maxModelNameLength-1]) + "…"
}

// formatCount keeps counts to at most three digits: 412, 6.8K, 30K, 2.9M.
func formatCount(value float64) string {
	if value < 999.5 {
		return fmt.Sprintf("%.0f", value)
	}
	units := []string{"K", "M", "G"}
	unit := 0
	value /= 1000
	for value >= 999.5 && unit < len(units)-1 {
		value /= 1000
		unit++
	}
	if value < 9.95 {
		return fmt.Sprintf("%.1f%s", value, units[unit])
	}
	return fmt.Sprintf("%.0f%s", value, units[unit])
}

func formatGB(bytes uint64) string {
	return fmt.Sprintf("%.1f GB", float64(bytes)/gibibyte)
}

// formatSeconds: "8s", "2m 5s".
func formatSeconds(seconds float64) string {
	total := int(seconds + 0.5)
	if total < 60 {
		return fmt.Sprintf("%ds", total)
	}
	return fmt.Sprintf("%dm %ds", total/60, total%60)
}
