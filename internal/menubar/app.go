// Package menubar shows the stats in the macOS menu bar: a compact item in the
// bar itself and graph blocks in its menu.
package menubar

import (
	"time"

	"github.com/toniarndt/mac-status/internal/errlog"
	"github.com/toniarndt/mac-status/internal/llm"
	"github.com/toniarndt/mac-status/internal/stats"
)

const updateInterval = 2 * time.Second

// Run shows the menu bar item and blocks forever. AppKit needs the main thread,
// which this package locks in its init, so call Run from main.
func Run() {
	go updateLoop()
	runStatusBar()
}

func updateLoop() {
	var sampler stats.Sampler
	llmMonitor := llm.NewMonitor()
	// A failure that repeats every 2 seconds is logged once, not on every update.
	var sampleErrors errlog.Logger
	cpu, memory, gpu := newHistory(), newHistory(), newHistory()
	received, sent, read, written := newHistory(), newHistory(), newHistory(), newHistory()
	generation, prefill := newHistory(), newHistory()
	// The first sample only sets the baseline for the CPU, network and disk deltas.
	_, err := sampler.Sample()
	sampleErrors.Report(err)
	ticker := time.NewTicker(updateInterval)
	for range ticker.C {
		// LLM servers are separate processes, so their state is shown even when
		// the Mac's own stats fail.
		llmStatus := llmMonitor.Read()
		generation.push(llmStatus.GenerationSpeed())
		prefill.push(llmStatus.PrefillSpeed())
		setGraph(llmGraphIndex, newLLMGraph(generation, prefill, llmStatus))
		current, err := sampler.Sample()
		sampleErrors.Report(err)
		if err != nil {
			setStatus(unknownStatus, []string{"Could not read stats (see log)"})
			continue
		}
		cpu.push(current.CPU)
		memory.push(current.Memory.Percent())
		gpu.push(current.GPU)
		received.push(current.ReceiveRate)
		sent.push(current.SendRate)
		read.push(current.ReadRate)
		written.push(current.WriteRate)
		texts := barTexts(current)
		texts.LLMLabel, texts.LLM, texts.LLMTone = llmBarTexts(llmStatus)
		setStatus(texts, nil)
		setGraph(usageGraphIndex, newUsageGraph(cpu, memory, gpu, current))
		setGraph(networkGraphIndex, newNetworkGraph(received, sent))
		setGraph(diskGraphIndex, newDiskGraph(read, written, current.Disk))
		setGraph(batteryGraphIndex, newBatteryGraph(current.Battery, current.System))
		setGraph(systemGraphIndex, newSystemGraph(current.System))
	}
}
