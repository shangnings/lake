package seed

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestFetchTHSStocksPaginatesAndMapsNames(t *testing.T) {
	const apiKey = "test-api-key"
	requestCount := 0

	client := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		requestCount++
		if got := r.Header.Get("X-api-key"); got != apiKey {
			t.Errorf("X-api-key = %q, want %q", got, apiKey)
		}
		if got := r.URL.Query().Get("asset_type"); got != "a-share" {
			t.Errorf("asset_type = %q, want a-share", got)
		}
		if got := r.URL.Query().Get("limit"); got != "2" {
			t.Errorf("limit = %q, want 2", got)
		}

		offset, err := strconv.Atoi(r.URL.Query().Get("offset"))
		if err != nil {
			t.Errorf("invalid offset: %v", err)
		}

		var items []StockSearchItem
		switch offset {
		case 0:
			items = []StockSearchItem{
				{
					ThsCode:   "600519.SH",
					Ticker:    "600519",
					Name:      "贵州茅台",
					Exchange:  "SH",
					AssetType: "a-share",
					ListDate:  "2001-08-27",
				},
				{
					ThsCode:   "000001.SZ",
					Ticker:    "000001",
					Name:      "平安银行",
					Exchange:  "SZ",
					AssetType: "a-share",
					ListDate:  "1991-04-03",
				},
			}
		case 2:
			items = []StockSearchItem{
				{
					ThsCode:   "300750.SZ",
					Ticker:    "300750",
					Name:      "宁德时代",
					Exchange:  "SZ",
					AssetType: "a-share",
					ListDate:  "2018-06-11",
				},
			}
		default:
			t.Fatalf("unexpected offset: %d", offset)
		}

		var body bytes.Buffer
		_ = json.NewEncoder(&body).Encode(map[string]interface{}{
			"code":    0,
			"message": "success",
			"data": map[string]interface{}{
				"timestamp": 1716105600000,
				"item":      items,
			},
		})
		return &http.Response{
			StatusCode: http.StatusOK,
			Status:     "200 OK",
			Header:     make(http.Header),
			Body:       io.NopCloser(&body),
		}, nil
	})}

	stocks, err := fetchTHSStocksWithClient(client, apiKey, "https://example.test", 2)
	if err != nil {
		t.Fatalf("fetchTHSStocksWithPageSize() error = %v", err)
	}
	if requestCount != 2 {
		t.Fatalf("request count = %d, want 2", requestCount)
	}
	if len(stocks) != 3 {
		t.Fatalf("stock count = %d, want 3", len(stocks))
	}

	if stocks[0].Code != "000001" || stocks[0].Name != "平安银行" {
		t.Errorf("first stock = %#v, want 000001 平安银行", stocks[0])
	}
	if stocks[1].Code != "300750" || stocks[1].Name != "宁德时代" {
		t.Errorf("second stock = %#v, want 300750 宁德时代", stocks[1])
	}
	if stocks[2].Code != "600519" || stocks[2].Name != "贵州茅台" {
		t.Errorf("third stock = %#v, want 600519 贵州茅台", stocks[2])
	}
	if stocks[2].ListingDate == nil {
		t.Error("listing date was not parsed")
	}
}

func TestStockItemsToEntitiesSkipsInvalidRowsAndFallsBackExchange(t *testing.T) {
	stocks := stockItemsToEntities([]StockSearchItem{
		{Ticker: "600000", Name: "浦发银行", ThsCode: "600000.SH", AssetType: "a-share"},
		{Ticker: "000002", Name: " ", ThsCode: "000002.SZ", AssetType: "a-share"},
		{Ticker: "510300", Name: "沪深300ETF", Exchange: "SH", AssetType: "fund-etf"},
		{Ticker: "830799", Name: "艾融软件", ThsCode: "830799.BJ", AssetType: "a-share", ListDate: "invalid"},
	})

	if len(stocks) != 2 {
		t.Fatalf("stock count = %d, want 2", len(stocks))
	}
	if stocks[0].Code != "600000" || stocks[0].Name != "浦发银行" {
		t.Errorf("first stock = %#v, want named 600000", stocks[0])
	}
	if stocks[1].Market != "BJ" {
		t.Errorf("market = %q, want BJ", stocks[1].Market)
	}
	if stocks[1].ListingDate != nil {
		t.Errorf("invalid listing date should be nil, got %v", stocks[1].ListingDate)
	}
}

func TestPrecompiledStockSeedsHaveNames(t *testing.T) {
	for _, stock := range SeedStocks() {
		if strings.TrimSpace(stock.Code) == "" {
			t.Fatal("precompiled stock has empty code")
		}
		if strings.TrimSpace(stock.Name) == "" {
			t.Errorf("precompiled stock %s has empty name", stock.Code)
		}
	}
}
