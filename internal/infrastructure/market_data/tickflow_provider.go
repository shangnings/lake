package market_data

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// tickFlowKLineResponse TickFlow K线API响应结构
type tickFlowKLineResponse struct {
	Data *tickFlowKLineData `json:"data,omitempty"`
}

type tickFlowKLineData struct {
	Timestamp []int64   `json:"timestamp"`
	Open      []float64 `json:"open"`
	High      []float64 `json:"high"`
	Low       []float64 `json:"low"`
	Close     []float64 `json:"close"`
	Volume    []float64 `json:"volume"`
	Amount    []float64 `json:"amount"`
}

// tickFlowQuoteItem TickFlow 实时行情单项
type tickFlowQuoteItem struct {
	Symbol    string  `json:"symbol"`
	LastPrice float64 `json:"last_price"`
	Open      float64 `json:"open"`
	High      float64 `json:"high"`
	Low       float64 `json:"low"`
	Volume    float64 `json:"volume"`
	Amount    float64 `json:"amount"`
	Ext       *tickFlowQuoteExt `json:"ext,omitempty"`
}

type tickFlowQuoteExt struct {
	Name      string  `json:"name"`
	ChangePct float64 `json:"change_pct"`
}

type tickFlowQuoteResponse struct {
	Data []tickFlowQuoteItem `json:"data,omitempty"`
}

// TickFlowProvider TickFlow行情数据提供者
type TickFlowProvider struct {
	client  *http.Client
	apiKey  string
	baseURL string
}

// NewTickFlowProvider 创建TickFlow行情数据提供者
func NewTickFlowProvider(apiKey string) *TickFlowProvider {
	return &TickFlowProvider{
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
		apiKey:  apiKey,
		baseURL: "https://api.tickflow.org/v1",
	}
}

// GetKLine 获取股票K线数据
func (p *TickFlowProvider) GetKLine(ctx context.Context, stockCode string, days int) ([]KLine, error) {
	if days <= 0 {
		days = 60
	}

	reqURL := fmt.Sprintf("%s/klines?symbol=%s&period=1d&count=%d&adjust=forward",
		p.baseURL, stockCode, days)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return nil, fmt.Errorf("create request failed: %w", err)
	}

	req.Header.Set("x-api-key", p.apiKey)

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

	var apiResp tickFlowKLineResponse
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return nil, fmt.Errorf("parse JSON failed: %w", err)
	}

	if apiResp.Data == nil || len(apiResp.Data.Timestamp) == 0 {
		return nil, fmt.Errorf("no kline data for stock %s", stockCode)
	}

	d := apiResp.Data
	n := len(d.Timestamp)
	klines := make([]KLine, 0, n)

	for i := 0; i < n; i++ {
		k := KLine{
			Time:   time.UnixMilli(d.Timestamp[i]),
			Open:   d.Open[i],
			High:   d.High[i],
			Low:    d.Low[i],
			Close:  d.Close[i],
			Volume: int64(d.Volume[i]),
		}
		klines = append(klines, k)
	}

	return klines, nil
}

// GetLatestQuote 获取股票最新报价
func (p *TickFlowProvider) GetLatestQuote(ctx context.Context, stockCode string) (*Quote, error) {
	reqURL := fmt.Sprintf("%s/quotes?symbols=%s", p.baseURL, stockCode)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return nil, fmt.Errorf("create request failed: %w", err)
	}

	req.Header.Set("x-api-key", p.apiKey)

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

	var apiResp tickFlowQuoteResponse
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return nil, fmt.Errorf("parse JSON failed: %w", err)
	}

	if len(apiResp.Data) == 0 {
		return nil, fmt.Errorf("no quote data for stock %s", stockCode)
	}

	// 从数组中匹配目标股票
	var item *tickFlowQuoteItem
	for i := range apiResp.Data {
		if apiResp.Data[i].Symbol == stockCode {
			item = &apiResp.Data[i]
			break
		}
	}
	if item == nil {
		item = &apiResp.Data[0]
	}

	var name string
	var changePct float64
	if item.Ext != nil {
		name = item.Ext.Name
		changePct = item.Ext.ChangePct
	}

	return &Quote{
		Code:    stockCode,
		Name:    name,
		Current: item.LastPrice,
		Percent: changePct,
		High:    item.High,
		Low:     item.Low,
		Open:    item.Open,
		Volume:  int64(item.Volume),
		Amount:  item.Amount,
	}, nil
}

// GetBatchQuotes 批量获取多只股票行情快照
// TickFlow 的 quotes 接口已支持 symbols 逗号分隔传参，可直接复用
// 通过传入多只股票代码一次获取
func (p *TickFlowProvider) GetBatchQuotes(ctx context.Context, codes []string) ([]BatchQuote, error) {
	if len(codes) == 0 {
		return nil, nil
	}

	normalized := normalizeAndDedup(codes)

	reqURL := fmt.Sprintf("%s/quotes?symbols=%s", p.baseURL, strings.Join(normalized, ","))

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return nil, fmt.Errorf("create request failed: %w", err)
	}

	req.Header.Set("x-api-key", p.apiKey)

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

	var apiResp tickFlowQuoteResponse
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return nil, fmt.Errorf("parse JSON failed: %w", err)
	}

	// 按请求顺序构建结果
	results := make([]BatchQuote, 0, len(normalized))
	for _, code := range normalized {
		bq := BatchQuote{ThsCode: code, Success: false}
		for _, item := range apiResp.Data {
			if item.Symbol == code {
				var name string
				var changePct float64
				if item.Ext != nil {
					name = item.Ext.Name
					changePct = item.Ext.ChangePct
				}
				bq = BatchQuote{
					ThsCode: code, Ticker: item.Symbol, Name: name,
					Current: item.LastPrice, Percent: changePct,
					High: item.High, Low: item.Low, Open: item.Open,
					Volume: int64(item.Volume), Turnover: item.Amount,
					Success: true,
				}
				break
			}
		}
		results = append(results, bq)
	}

	return results, nil
}

// GetBatchValuations 返回空（TickFlow 不提供估值接口）
func (p *TickFlowProvider) GetBatchValuations(ctx context.Context, thscodes []string) ([]ValuationSnapshot, error) {
	return nil, nil
}

// GetBatchKLines 返回空（TickFlow 不提供批量K线接口）
func (p *TickFlowProvider) GetBatchKLines(ctx context.Context, thscodes []string, interval string, startMs, endMs int64) ([]BatchKLine, error) {
	return nil, nil
}

// Ensure interface compliance
var _ MarketDataService = (*TickFlowProvider)(nil)
