package stats

import (
	"testing"
)

func TestReadSystem(t *testing.T) {
	system, err := readSystem()
	if err != nil {
		t.Fatal(err)
	}
	if system.Uptime <= 0 || system.Chip == "" || system.OSVersion == "" {
		t.Errorf("implausible system info: %+v", system)
	}
}

func TestParsePowerMode(t *testing.T) {
	tests := []struct {
		name      string
		output    string
		wantMode  int
		wantFound bool
		wantErr   bool
	}{
		{"high power", "System-wide power settings:\nCurrently in use:\n standby              1\n powermode            2\n", 2, true, false},
		{"automatic", " powermode            0\n", 0, true, false},
		{"mac without energy modes", " standby              1\n lowpowermode         0\n", 0, false, false},
		{"garbled value", " powermode            x\n", 0, false, true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			mode, found, err := parsePowerMode(test.output)
			if mode != test.wantMode || found != test.wantFound || (err != nil) != test.wantErr {
				t.Errorf("parsePowerMode() = %d, %v, %v, want %d, %v, error %v", mode, found, err, test.wantMode, test.wantFound, test.wantErr)
			}
		})
	}
}

func TestReadEnergyMode(t *testing.T) {
	if _, err := readEnergyMode(); err != nil {
		t.Fatal(err)
	}
}
