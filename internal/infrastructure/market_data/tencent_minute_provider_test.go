package market_data

import "testing"

func TestParseTencentMinuteRow(t *testing.T) {
	row := []interface{}{
		"202612111456",
		"218.24",
		"218.30",
		"218.30",
		"218.23",
		"1422.00",
		map[string]interface{}{},
		"2.12",
	}

	kline, err := parseTencentMinuteRow(row)
	if err != nil {
		t.Fatalf("parseTencentMinuteRow returned error: %v", err)
	}
	if kline.Time.Format("2006-01-02 15:04") != "2026-12-11 14:56" {
		t.Fatalf("unexpected minute time: %s", kline.Time.Format("2006-01-02 15:04"))
	}
	if kline.Open != 218.24 || kline.Close != 218.30 || kline.Volume != 1422 {
		t.Fatalf("unexpected minute kline: %+v", kline)
	}
}
