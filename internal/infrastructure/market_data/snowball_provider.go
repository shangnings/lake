package market_data

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// snowballKLineResponse 雪球K线API响应结构
type snowballKLineResponse struct {
	Data *snowballKLineData `json:"data,omitempty"`
}

type snowballKLineData struct {
	Item [][]interface{} `json:"item"`
}

// SnowballProvider 雪球行情数据提供者
type SnowballProvider struct {
	client  *http.Client
	token   string
	baseURL string
}

// NewSnowballProvider 创建雪球行情数据提供者
func NewSnowballProvider(token string) *SnowballProvider {
	return &SnowballProvider{
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
		token:   token,
		baseURL: "https://stock.xueqiu.com/v5/stock/chart/kline.json",
	}
}

// GetKLine 获取股票K线数据
func (p *SnowballProvider) GetKLine(ctx context.Context, stockCode string, days int) ([]KLine, error) {
	if days <= 0 {
		days = 60
	}

	symbol := toXueqiuSymbol(stockCode)
	if symbol == "" {
		return nil, fmt.Errorf("invalid stock code: %s", stockCode)
	}

	// 请求最近的K线数据
	now := time.Now()
	begin := now.AddDate(0, 0, -days*2).UnixMilli()

	reqURL := fmt.Sprintf("%s?symbol=%s&begin=%d&period=day&count=%d&type=before",
		p.baseURL, symbol, begin, days)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return nil, fmt.Errorf("create request failed: %w", err)
	}

	// 雪球需要模拟浏览器
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")
	req.Header.Set("Referer", "https://xueqiu.com/")
	req.Header.Set("Cookie", "xq_a_token="+p.token)

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response failed: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(body))
	}

	var apiResp snowballKLineResponse
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return nil, fmt.Errorf("parse JSON failed: %w", err)
	}

	if apiResp.Data == nil || len(apiResp.Data.Item) == 0 {
		return nil, fmt.Errorf("no kline data for stock %s", stockCode)
	}

	klines := make([]KLine, 0, len(apiResp.Data.Item))
	for _, item := range apiResp.Data.Item {
		k, err := parseSnowballKLineItem(item)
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
func (p *SnowballProvider) GetLatestQuote(ctx context.Context, stockCode string) (*Quote, error) {
	klines, err := p.GetKLine(ctx, stockCode, 1)
	if err != nil {
		return nil, err
	}
	if len(klines) == 0 {
		return nil, fmt.Errorf("no quote data for stock %s", stockCode)
	}

	k := klines[0]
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
// 雪球不提供官方批量报价接口，回退为逐只获取
func (p *SnowballProvider) GetBatchQuotes(ctx context.Context, codes []string) ([]BatchQuote, error) {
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

// GetBatchValuations 返回空（雪球不提供估值接口）
func (p *SnowballProvider) GetBatchValuations(ctx context.Context, thscodes []string) ([]ValuationSnapshot, error) {
	return nil, nil
}

// GetBatchKLines 返回空（雪球不提供批量K线接口）
func (p *SnowballProvider) GetBatchKLines(ctx context.Context, thscodes []string, interval string, startMs, endMs int64) ([]BatchKLine, error) {
	return nil, nil
}

// toXueqiuSymbol 转换为雪球symbol格式
// 沪市（60/68开头）→ SH{code}，深市（00/30开头）→ SZ{code}
func toXueqiuSymbol(code string) string {
	code = extractCode(code)
	if code == "" {
		return ""
	}
	if strings.HasPrefix(code, "60") || strings.HasPrefix(code, "68") {
		return "SH" + code
	}
	return "SZ" + code
}

// parseSnowballKLineItem 解析雪球单根K线数据
// 雪球item结构: [timestamp, open, high, low, close, volume, amount, ...]
func parseSnowballKLineItem(item []interface{}) (KLine, error) {
	if len(item) < 6 {
		return KLine{}, fmt.Errorf("invalid kline item length: %d", item)
	}

	var timestamp int64
	var open, high, low, closeVal float64
	var volume int64

	switch v := item[0].(type) {
	case float64:
		timestamp = int64(v)
	case int64:
		timestamp = v
	case json.Number:
		t, _ := v.Int64()
		timestamp = t
	default:
		return KLine{}, fmt.Errorf("invalid timestamp type")
	}

	parseFloat := func(idx int) (float64, error) {
		switch v := item[idx].(type) {
		case float64:
			return v, nil
		case string:
			return strconv.ParseFloat(v, 64)
		case json.Number:
			return v.Float64()
		default:
			return 0, fmt.Errorf("invalid float at index %d", idx)
		}
	}

	if v, err := parseFloat(1); err == nil {
		open = v
	}
	if v, err := parseFloat(2); err == nil {
		high = v
	}
	if v, err := parseFloat(3); err == nil {
		low = v
	}
	if v, err := parseFloat(4); err == nil {
		closeVal = v
	}
	if v, err := parseFloat(5); err == nil {
		volume = int64(v)
	}

	return KLine{
		Time:   time.UnixMilli(timestamp),
		Open:   open,
		High:   high,
		Low:    low,
		Close:  closeVal,
		Volume: volume,
	}, nil
}

// Ensure interface compliance
var _ MarketDataService = (*SnowballProvider)(nil)
