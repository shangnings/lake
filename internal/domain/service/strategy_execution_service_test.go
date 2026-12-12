package service

import (
	"testing"

	"github.com/shangnings/lake/internal/domain/entity"
)

func TestFilterStrategyStocksExcludesIndices(t *testing.T) {
	stocks := []*entity.Stock{
		{Code: "600519", InstrumentType: "stock"},
		{Code: "000001.SH", InstrumentType: "index"},
		{Code: "000001", InstrumentType: "stock"},
	}

	filtered := filterStrategyStocks(stocks)
	if len(filtered) != 2 {
		t.Fatalf("filtered count = %d, want 2", len(filtered))
	}
	for _, stock := range filtered {
		if stock.InstrumentType == "index" {
			t.Fatalf("index %s was not filtered", stock.Code)
		}
	}
}
