package market_data

import (
	"testing"
	"time"
)

func TestParseKLineStringDaily(t *testing.T) {
	kline, err := parseKLineString("2026-12-11,10.10,10.35,10.40,10.05,123456,0,0,0,0,0")
	if err != nil {
		t.Fatalf("parseKLineString returned error: %v", err)
	}

	if kline.Open != 10.10 || kline.Close != 10.35 || kline.Volume != 123456 {
		t.Fatalf("unexpected kline values: %+v", kline)
	}
	if kline.Time.Format("2006-01-02 15:04") != "2026-12-11 00:00" {
		t.Fatalf("unexpected kline time: %s", kline.Time.Format(time.RFC3339))
	}
}

func TestParseKLineStringMinute(t *testing.T) {
	kline, err := parseKLineString("2026-12-11 09:35,10.10,10.35,10.40,10.05,123456,0,0,0,0,0")
	if err != nil {
		t.Fatalf("parseKLineString returned error: %v", err)
	}

	if kline.Time.Format("2006-01-02 15:04") != "2026-12-11 09:35" {
		t.Fatalf("unexpected minute time: %s", kline.Time.Format(time.RFC3339))
	}
}
