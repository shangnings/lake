package controller

import "testing"

func TestNormalizeStockMarket(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		want      string
		wantValid bool
	}{
		{name: "all empty", input: "", want: "", wantValid: true},
		{name: "all keyword", input: " all ", want: "", wantValid: true},
		{name: "shanghai", input: " sh ", want: "SH", wantValid: true},
		{name: "shenzhen", input: "sz", want: "SZ", wantValid: true},
		{name: "beijing", input: "Bj", want: "BJ", wantValid: true},
		{name: "invalid", input: "HK", want: "", wantValid: false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, valid := normalizeStockMarket(test.input)
			if got != test.want || valid != test.wantValid {
				t.Fatalf("normalizeStockMarket(%q) = (%q, %v), want (%q, %v)",
					test.input, got, valid, test.want, test.wantValid)
			}
		})
	}
}

func TestParsePositiveInt(t *testing.T) {
	tests := []struct {
		value    string
		fallback int
		max      int
		want     int
	}{
		{value: "", fallback: 20, max: 200, want: 20},
		{value: "0", fallback: 20, max: 200, want: 20},
		{value: "-1", fallback: 20, max: 200, want: 20},
		{value: "35", fallback: 20, max: 200, want: 35},
		{value: "500", fallback: 20, max: 200, want: 200},
	}

	for _, test := range tests {
		if got := parsePositiveInt(test.value, test.fallback, test.max); got != test.want {
			t.Errorf("parsePositiveInt(%q, %d, %d) = %d, want %d",
				test.value, test.fallback, test.max, got, test.want)
		}
	}
}
