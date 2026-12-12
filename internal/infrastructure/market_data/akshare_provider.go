package market_data

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

// AKShareProvider 通过 chan-service 调用 AKShare 获取行情数据
type AKShareProvider struct {
	chanServiceURL string
	timeout        time.Duration
}

// NewAKShareProvider 创建AKShare数据源提供者
func NewAKShareProvider() *AKShareProvider {
	baseURL := strings.TrimRight(os.Getenv("LAKE_CHAN_SERVICE_URL"), "/")
	if baseURL == "" {
		baseURL = "http://localhost:9081"
	}
	return &AKShareProvider{
		chanServiceURL: baseURL,
		timeout:        60 * time.Second,
	}
}

// GetKLine 获取股票K线数据
func (p *AKShareProvider) GetKLine(ctx context.Context, stockCode string, days int) ([]KLine, error) {
	if days <= 0 {
		days = 60
	}

	code := extractCode(stockCode)
	if code == "" {
		return nil, fmt.Errorf("invalid stock code: %s", stockCode)
	}

	endpoint := fmt.Sprintf(
		"%s/api/kline/akshare/%s?days=%d",
		p.chanServiceURL,
		url.PathEscape(code),
		days,
	)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("create akshare request failed: %w", err)
	}
	resp, err := (&http.Client{Timeout: p.timeout}).Do(req)
	if err != nil {
		return nil, fmt.Errorf("chan-service akshare request failed: %w", err)
	}
	defer resp.Body.Close()

	output, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read chan-service akshare response failed: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		var errorResponse struct {
			Detail string `json:"detail"`
		}
		if json.Unmarshal(output, &errorResponse) == nil && errorResponse.Detail != "" {
			return nil, fmt.Errorf("chan-service akshare: %s", errorResponse.Detail)
		}
		return nil, fmt.Errorf("chan-service akshare returned status %d", resp.StatusCode)
	}

	// 解析JSON输出
	var rawData interface{}
	if err := json.Unmarshal(output, &rawData); err != nil {
		return nil, fmt.Errorf("parse akshare output failed: %w", err)
	}

	// 检查是否是错误响应
	if errMap, ok := rawData.(map[string]interface{}); ok {
		if errMsg, has := errMap["error"]; has {
			return nil, fmt.Errorf("akshare: %v", errMsg)
		}
	}

	// 解析K线数组 [timestamp_ms, open, high, low, close, volume]
	items, ok := rawData.([]interface{})
	if !ok {
		return nil, fmt.Errorf("unexpected akshare output format")
	}

	if len(items) == 0 {
		return nil, fmt.Errorf("no kline data for stock %s", stockCode)
	}

	// 检查是否返回了错误信息（[]interface{} 中可能是 error object）
	if firstItem, ok := items[0].(map[string]interface{}); ok {
		if errMsg, has := firstItem["error"]; has {
			return nil, fmt.Errorf("akshare: %v", errMsg)
		}
	}

	klines := make([]KLine, 0, len(items))
	for _, item := range items {
		arr, ok := item.([]interface{})
		if !ok || len(arr) < 6 {
			continue
		}

		k, err := parseAKShareKLine(arr)
		if err != nil {
			continue
		}
		klines = append(klines, k)
	}

	if len(klines) == 0 {
		return nil, fmt.Errorf("no valid kline data for stock %s", stockCode)
	}

	return klines, nil
}

// GetLatestQuote 获取股票最新报价（基于最近一根K线）
func (p *AKShareProvider) GetLatestQuote(ctx context.Context, stockCode string) (*Quote, error) {
	klines, err := p.GetKLine(ctx, stockCode, 5)
	if err != nil {
		return nil, err
	}
	if len(klines) == 0 {
		return nil, fmt.Errorf("no quote data for stock %s", stockCode)
	}

	k := klines[len(klines)-1]
	return &Quote{
		Code:    stockCode,
		Current: k.Close,
		Open:    k.Open,
		High:    k.High,
		Low:     k.Low,
		Volume:  k.Volume,
	}, nil
}

// GetBatchQuotes 批量获取多只股票行情快照
// AKShare 不提供官方批量接口，回退为逐只获取
func (p *AKShareProvider) GetBatchQuotes(ctx context.Context, codes []string) ([]BatchQuote, error) {
	if len(codes) == 0 {
		return nil, nil
	}

	normalized := normalizeAndDedup(codes)
	results := make([]BatchQuote, 0, len(normalized))

	for _, code := range normalized {
		quote, err := p.GetLatestQuote(ctx, code)
		if err != nil {
			results = append(results, BatchQuote{ThsCode: code, Success: false})
			continue
		}
		results = append(results, BatchQuote{
			ThsCode: code, Ticker: quote.Code, Current: quote.Current,
			High: quote.High, Low: quote.Low, Open: quote.Open,
			Volume: quote.Volume, Success: true,
		})
	}

	return results, nil
}

// GetBatchValuations 返回空（AKShare 不提供估值接口）
func (p *AKShareProvider) GetBatchValuations(ctx context.Context, thscodes []string) ([]ValuationSnapshot, error) {
	return nil, nil
}

// GetBatchKLines 返回空（AKShare 不提供批量K线接口）
func (p *AKShareProvider) GetBatchKLines(ctx context.Context, thscodes []string, interval string, startMs, endMs int64) ([]BatchKLine, error) {
	return nil, nil
}

// parseAKShareKLine 解析单根K线
// AKShare输出格式: [timestamp_ms, open, high, low, close, volume]
func parseAKShareKLine(item []interface{}) (KLine, error) {
	parseFloat := func(v interface{}) float64 {
		switch val := v.(type) {
		case float64:
			return val
		case string:
			f, _ := strconv.ParseFloat(val, 64)
			return f
		case int:
			return float64(val)
		case int64:
			return float64(val)
		case json.Number:
			f, _ := val.Float64()
			return f
		default:
			return 0
		}
	}

	parseInt := func(v interface{}) int64 {
		switch val := v.(type) {
		case float64:
			return int64(val)
		case string:
			i, _ := strconv.ParseInt(val, 10, 64)
			return i
		case int:
			return int64(val)
		case int64:
			return val
		case json.Number:
			i, _ := val.Int64()
			return i
		default:
			return 0
		}
	}

	// item[0] = timestamp in milliseconds
	var timestamp int64
	switch v := item[0].(type) {
	case float64:
		timestamp = int64(v)
	case int64:
		timestamp = v
	case string:
		// Try millisecond timestamp or date string
		if strings.Contains(v, "-") {
			t, err := time.Parse("2006-01-02", v[:10])
			if err == nil {
				timestamp = t.UnixMilli()
			}
		} else {
			timestamp, _ = strconv.ParseInt(v, 10, 64)
		}
	default:
		timestamp = parseInt(item[0])
	}

	return KLine{
		Time:   time.UnixMilli(timestamp),
		Open:   parseFloat(item[1]),
		High:   parseFloat(item[2]),
		Low:    parseFloat(item[3]),
		Close:  parseFloat(item[4]),
		Volume: parseInt(item[5]),
	}, nil
}

// Ensure interface compliance
var _ MarketDataService = (*AKShareProvider)(nil)
