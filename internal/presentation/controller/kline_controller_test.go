package controller

import (
	"net/http"
	"net/http/httptest"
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

func TestFetchKLineFromChanService(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/kline/600519" {
			t.Fatalf("path = %s", r.URL.Path)
		}
		if r.URL.Query().Get("days") != "20" {
			t.Fatalf("days = %s", r.URL.Query().Get("days"))
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"stock_code":"600519.SH",
			"period":"day",
			"klines":[{"date":"2026-12-11","date_ms":1765382400000,"open":10,"high":11,"low":9,"close":10.5,"volume":100}]
		}`))
	}))
	defer server.Close()

	response, err := fetchKLineFromChanService("600519", 20, "forward", server.URL)
	if err != nil {
		t.Fatal(err)
	}
	if response.StockCode != "600519.SH" || len(response.KLines) != 1 {
		t.Fatalf("unexpected response: %+v", response)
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
