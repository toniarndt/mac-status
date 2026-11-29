package stats

import "testing"

func TestMemoryPercent(t *testing.T) {
	tests := []struct {
		name   string
		memory MemoryUsage
		want   float64
	}{
		{"half used", MemoryUsage{Used: 8, Total: 16}, 50},
		{"unknown total", MemoryUsage{Used: 8, Total: 0}, 0},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := test.memory.Percent(); got != test.want {
				t.Errorf("percent() = %v, want %v", got, test.want)
			}
		})
	}
}

func TestMemoryUsed(t *testing.T) {
	tests := []struct {
		name                    string
		total, free, fileBacked uint64
		want                    uint64
	}{
		{"activity monitor example", 24, 1, 6, 17},
		{"nothing used", 24, 20, 4, 0},
		{"inconsistent counters", 24, 20, 10, 0},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := memoryUsed(test.total, test.free, test.fileBacked); got != test.want {
				t.Errorf("memoryUsed() = %v, want %v", got, test.want)
			}
		})
	}
}

func TestReadMemory(t *testing.T) {
	memory, err := readMemory()
	if err != nil {
		t.Fatal(err)
	}
	if memory.Total == 0 || memory.Used == 0 || memory.Used > memory.Total {
		t.Errorf("implausible memory: %+v", memory)
	}
	// Activity Monitor's "Memory Used" includes app, wired and compressed memory.
	if parts := memory.App + memory.Wired + memory.Compressed; parts > memory.Used {
		t.Errorf("app + wired + compressed = %d exceeds used = %d", parts, memory.Used)
	}
}
