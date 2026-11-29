package stats

import "testing"

func TestBytesPerSecond(t *testing.T) {
	tests := []struct {
		name              string
		previous, current uint64
		seconds           float64
		want              float64
	}{
		{"steady", 1000, 5000, 2, 2000},
		{"counter reset", 5000, 100, 2, 0},
		{"no time elapsed", 1000, 5000, 0, 0},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := bytesPerSecond(test.previous, test.current, test.seconds); got != test.want {
				t.Errorf("bytesPerSecond() = %v, want %v", got, test.want)
			}
		})
	}
}

func TestReadNetwork(t *testing.T) {
	if _, err := readNetwork(); err != nil {
		t.Fatal(err)
	}
}
