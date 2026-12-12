package service

import "testing"

func TestNormalizeWatchlistStockCode(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{input: "600519", want: "600519"},
		{input: " 600519.sh ", want: "600519.SH"},
		{input: "000001.SZ", want: "000001.SZ"},
		{input: "000001.SH", want: "000001.SH"},
		{input: "920000.BJ", want: "920000.BJ"},
		{input: "", want: ""},
	}

	for _, test := range tests {
		if got := normalizeWatchlistStockCode(test.input); got != test.want {
			t.Errorf("normalizeWatchlistStockCode(%q) = %q, want %q", test.input, got, test.want)
		}
	}
}
