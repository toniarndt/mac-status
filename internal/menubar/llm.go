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

// llmBarTexts is the menu bar column: "PP/41%" while a prompt is processed
// ("PP/1.6K" tokens done when its size is unknown),
// "GEN/65t/s" while tokens are generated, "LLM/load" while a model loads,
// "LLM/–" without a loaded model, "LLM/on" when no server reports live data
// (a loaded model may be busy) and "LLM/idle" otherwise. Without a running
// server the column is left out.
// shortcut: with one server with and one without live data, "idle" only covers
// the one with live data.
func llmBarTexts(status llm.Status) (label, value, tone string) {
	if len(status.Servers) == 0 {
		return "", "", ""
	}
	// Prefill goes first: it is what keeps the reply from starting.
	if processed, total, ok := status.PrefillTokens(); ok {
		// Ollama does not know the prompt size while it reads it.
		if total == 0 {
			return "PP", formatCount(float64(processed)), "green"
		}
		return "PP", formatPercent(min(float64(processed)/float64(total), 1) * 100), "green"
	}
	if status.Generating() {
		// 0 means not measured yet (see requestLine).
		if speed := status.GenerationSpeed(); speed > 0 {
			return "GEN", formatCount(speed) + "t/s", "green"
		}
		return "GEN", "…", "green"
	}
	if status.Loading() {
		return "LLM", "load", "yellow"
	}
	if len(status.Models()) == 0 {
		return "LLM", "–", ""
	}
	if !status.Live() {
		return "LLM", "on", ""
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

// newLLMGraph shows the running servers next to the title, generation and
// prefill speed over time (only for servers with live data), then per server
// one line per loaded model with its live requests below it, the model memory
// and the session totals. With several servers each one starts with its name
// and memory. Without a running server the block is empty and hidden.
func newLLMGraph(generation, prefill history, status llm.Status) menuGraph {
	// A fixed title: hidden series are stored under it.
	graph := menuGraph{Title: "LLM"}
	if len(status.Servers) == 0 {
		return graph
	}
	if status.Live() {
		graph.Series = []graphSeries{tokenSeries("Gen", generation), tokenSeries("PP", prefill)}
	}
	several := len(status.Servers) > 1
	for _, server := range status.Servers {
		graph.Header = append(graph.Header, footerPart{Text: server.Name})
		if several {
			graph.Footer = append(graph.Footer, modelMemoryLine(server, true))
		}
		for _, model := range server.Models {
			graph.Footer = append(graph.Footer, modelLines(model)...)
		}
		if len(server.Models) == 0 {
			graph.Footer = append(graph.Footer, plainLine("No model loaded"))
		}
		if !several && server.MemoryUsed > 0 {
			graph.Footer = append(graph.Footer, modelMemoryLine(server, false))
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
	head := plainLine(shortName(model.Name))
	// A cloud model (Claude Code) takes no memory on this Mac.
	if model.Size > 0 {
		head.Parts = append(head.Parts, footerPart{Text: formatGB(model.Size)})
	}
	if model.LastSpeed > 0 && !model.Busy() {
		head.Parts = append(head.Parts, footerPart{Text: formatCount(model.LastSpeed) + " t/s"})
	}
	if model.Sessions > 1 {
		head.Parts = append(head.Parts, footerPart{Text: fmt.Sprintf("%d sessions", model.Sessions)})
	}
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

// prefillLine: "  PP · 12K/30K · 6.8K t/s · 3s" with a progress bar and "41%".
// Without a known prompt size (Ollama) it is "  PP · 1.6K tok · 812 t/s", without bar.
func prefillLine(prefill llm.Prefill) footerLine {
	if prefill.Total == 0 {
		return requestLine("  PP", formatCount(float64(prefill.Processed))+" tok", prefill.Speed)
	}
	line := requestLine("  PP", formatCount(float64(prefill.Processed))+"/"+formatCount(float64(prefill.Total)), prefill.Speed)
	if prefill.ETA > 0 {
		line.Parts = append(line.Parts, footerPart{Text: formatSeconds(prefill.ETA)})
	}
	// A zero fill hides the bar, so a just-started prefill shows an empty sliver.
	line.Fill = max(prefill.Progress(), 0.001)
	line.FillLabel = formatPercent(prefill.Progress() * 100)
	return line
}

// generationLine: "  Gen · 412 tok · 65 t/s", or "  Gen · 65 t/s" while the
// token count is unknown (Claude Code).
func generationLine(generation llm.Generation) footerLine {
	amount := ""
	if generation.Tokens > 0 {
		amount = formatCount(float64(generation.Tokens)) + " tok"
	}
	return requestLine("  Gen", amount, generation.Speed)
}

// requestLine is a request line: the label in green, then the amount (left out
// when empty) and the speed. A speed of 0 is never true while a model works but
// means not measured yet (Ollama and Claude Code need two readings), so it is
// left out too.
func requestLine(label, amount string, speed float64) footerLine {
	line := footerLine{Parts: []footerPart{{Text: label, Tone: "green"}}}
	if amount != "" {
		line.Parts = append(line.Parts, footerPart{Text: amount})
	}
	if speed > 0 {
		line.Parts = append(line.Parts, footerPart{Text: formatCount(speed) + " t/s"})
	}
	return line
}

// modelMemoryLine shows the model memory of a server: "Models 19.6/31.0 GB"
// with a fill bar when the server has a limit, "Models 1.4 GB" otherwise. A named
// line starts with the server instead ("Ollama · 1.4 GB", just "Ollama" while
// no model is loaded).
func modelMemoryLine(server llm.Server, named bool) footerLine {
	if named && server.MemoryUsed == 0 {
		return plainLine(server.Name)
	}
	amount := formatGB(server.MemoryUsed)
	if server.MemoryLimit > 0 {
		amount = formatAmount(server.MemoryUsed, server.MemoryLimit, gibibyte)
	}
	line := plainLine("Models " + amount)
	if named {
		line = plainLine(server.Name, amount)
	}
	if server.MemoryLimit > 0 {
		line.Fill = float64(server.MemoryUsed) / float64(server.MemoryLimit)
		line.FillLabel = formatPercent(min(line.Fill, 1) * 100)
	}
	return line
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

// shortName cuts long model names with an ellipsis. In "project · model"
// (Claude Code) the project is cut, so the model stays readable.
func shortName(name string) string {
	runes := []rune(name)
	if len(runes) <= maxModelNameLength {
		return name
	}
	if project, model, ok := strings.Cut(name, " · "); ok {
		if keep := maxModelNameLength - len([]rune(model)) - len([]rune(" · ")) - 1; keep > 0 {
			return string([]rune(project)[:keep]) + "… · " + model
		}
	}
	return string(runes[:maxModelNameLength-1]) + "…"
}
