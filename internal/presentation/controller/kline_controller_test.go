package controller

import (
	"testing"
	"time"

	"github.com/shangnings/lake/internal/infrastructure/market_data"
)

func TestIsMinuteKLinePeriod(t *testing.T) {
	for _, period := range []string{"1min", "5min", "15min", "30min", "60min"} {
		if !isMinuteKLinePeriod(period) {
			t.Fatalf("expected %s to be a minute period", period)
		}
	}
	for _, period := range []string{"day", "week", "month", ""} {
		if isMinuteKLinePeriod(period) {
			t.Fatalf("expected %s not to be a minute period", period)
		}
	}
}

func TestMinuteKLineResponseFormatsTime(t *testing.T) {
	response := minuteKLineResponse("603986", "5min", []market_data.KLine{
		{
			Time:  time.Date(2026, 12, 11, 9, 35, 0, 0, time.FixedZone("CST", 8*3600)),
			Open:  10,
			High:  11,
			Low:   9,
			Close: 10.5,
		},
	})

	if response.Period != "5min" || len(response.KLines) != 1 {
		t.Fatalf("unexpected response: %+v", response)
	}
	if response.KLines[0].Date != "2026-12-11 09:35" {
		t.Fatalf("unexpected date: %s", response.KLines[0].Date)
	}
}
