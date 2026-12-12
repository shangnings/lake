package market_data

import "testing"

func TestToThsCodePreservesIndexSuffixes(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{input: "600519", want: "600519.SH"},
		{input: "000001", want: "000001.SZ"},
		{input: "000001.SH", want: "000001.SH"},
		{input: "399006.SZ", want: "399006.SZ"},
		{input: "000510.CSI", want: "000510.CSI"},
		{input: "886042.TI", want: "886042.TI"},
	}
	for _, test := range tests {
		if got := toThsCode(test.input); got != test.want {
			t.Errorf("toThsCode(%q) = %q, want %q", test.input, got, test.want)
		}
	}
}

func TestIsAShareIndexCode(t *testing.T) {
	for _, code := range []string{"000001.SH", "399001.SZ", "399006.SZ", "899050.BJ", "886042.TI"} {
		if !isAShareIndexCode(code) {
			t.Errorf("isAShareIndexCode(%q) = false, want true", code)
		}
	}
	for _, code := range []string{"000001.SZ", "600519.SH"} {
		if isAShareIndexCode(code) {
			t.Errorf("isAShareIndexCode(%q) = true, want false", code)
		}
	}
}
