package stats

import "testing"

func TestReadBattery(t *testing.T) {
	battery := readBattery()
	if !battery.Present {
		t.Skip("no internal battery on this machine")
	}
	if battery.Percent < 0 || battery.Percent > 100 {
		t.Errorf("implausible battery: %+v", battery)
	}
}

func TestParseBatteryHealth(t *testing.T) {
	tests := []struct {
		name      string
		output    string
		want      BatteryHealth
		wantFound bool
		wantErr   bool
	}{
		{
			"laptop",
			`{"SPPowerDataType":[{"_name":"spbattery_information","sppower_battery_health_info":{"sppower_battery_cycle_count":11,"sppower_battery_health":"Good","sppower_battery_health_maximum_capacity":"100 %"}},{"_name":"sppower_information"}]}`,
			BatteryHealth{MaximumCapacity: "100%", Cycles: 11, Condition: "Good"}, true, false,
		},
		{"desktop", `{"SPPowerDataType":[{"_name":"sppower_information"}]}`, BatteryHealth{}, false, false},
		{"garbled", `not json`, BatteryHealth{}, false, true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			health, found, err := parseBatteryHealth([]byte(test.output))
			if health != test.want || found != test.wantFound || (err != nil) != test.wantErr {
				t.Errorf("parseBatteryHealth() = %+v, %v, %v, want %+v, %v, error %v", health, found, err, test.want, test.wantFound, test.wantErr)
			}
		})
	}
}

func TestReadBatteryHealth(t *testing.T) {
	health, found, err := readBatteryHealth()
	if err != nil {
		t.Fatal(err)
	}
	if !found {
		t.Skip("no battery on this machine")
	}
	if health.MaximumCapacity == "" || health.Condition == "" {
		t.Errorf("implausible battery health: %+v", health)
	}
}
