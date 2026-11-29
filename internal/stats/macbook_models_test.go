package stats

import "testing"

func TestModelYear(t *testing.T) {
	tests := []struct {
		identifier string
		want       string
	}{
		{"Mac17,9", "2026"},             // MacBook Pro (14-inch, M5 Pro or M5 Max)
		{"Mac17,2", "2025"},             // MacBook Pro (14-inch, M5)
		{"MacBookPro15,1", "2018/2019"}, // reused for the 2018 and 2019 15-inch models
		{"MacBookAir10,1", "2020"},      // MacBook Air (M1, 2020)
		{"MacBook5,2", "2009"},          // Early and Mid 2009: one year
		{"Mac16,10", ""},                // a Mac mini, not a MacBook
	}
	for _, test := range tests {
		t.Run(test.identifier, func(t *testing.T) {
			if got := modelYear(test.identifier); got != test.want {
				t.Errorf("modelYear(%q) = %q, want %q", test.identifier, got, test.want)
			}
		})
	}
}
