package market_data

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAKShareProviderUsesChanService(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/kline/akshare/600519" {
			t.Fatalf("path = %s", r.URL.Path)
		}
		if r.URL.Query().Get("days") != "5" {
			t.Fatalf("days = %s", r.URL.Query().Get("days"))
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[[1765382400000,10,11,9,10.5,1000]]`))
	}))
	defer server.Close()

	t.Setenv("LAKE_CHAN_SERVICE_URL", server.URL)
	provider := NewAKShareProvider()
	klines, err := provider.GetKLine(context.Background(), "600519", 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(klines) != 1 || klines[0].Close != 10.5 {
		t.Fatalf("unexpected klines: %+v", klines)
	}
}
