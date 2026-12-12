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

// sinaKLine 新浪API返回的单根K线结构
type sinaKLine struct {
	Day    string `json:"day"`
	Open   string `json:"open"`
	High   string `json:"high"`
	Low    string `json:"low"`
	Close  string `json:"close"`
	Volume string `json:"volume"` // 单位：股
}

// SinaProvider 新浪财经行情数据提供者
type SinaProvider struct {
	client  *http.Client
	baseURL string
}

// NewSinaProvider 创建新浪财经行情数据提供者
func NewSinaProvider() *SinaProvider {
	return &SinaProvider{
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
		baseURL: "http://money.finance.sina.com.cn/quotes_service/api/json_v2.php/CN_MarketData.getKLineData",
	}
}

// GetKLine 获取股票K线数据
func (p *SinaProvider) GetKLine(ctx context.Context, stockCode string, days int) ([]KLine, error) {
	// 提取纯数字代码
	code := extractCode(stockCode)
	if code == "" {
		return nil, fmt.Errorf("invalid stock code: %s", stockCode)
	}

	// 转换为新浪symbol格式：sh600519 或 sz000858
	symbol := toSinaSymbol(code)

	// 构建请求URL
	reqURL := fmt.Sprintf("%s?symbol=%s&scale=240&ma=no&datalen=%d",
		p.baseURL, symbol, days)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return nil, fmt.Errorf("create request failed: %w", err)
	}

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

	// 新浪API可能返回 null 或空数组
	if string(body) == "null" || len(body) <= 2 {
		return nil, fmt.Errorf("no kline data for stock %s", stockCode)
	}

	var apiResp []sinaKLine
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return nil, fmt.Errorf("parse JSON failed: %w", err)
	}

	if len(apiResp) == 0 {
		return nil, fmt.Errorf("no kline data for stock %s", stockCode)
	}

	klines := make([]KLine, 0, len(apiResp))
	for _, item := range apiResp {
		k, err := parseSinaKLine(item)
		if err != nil {
			// 跳过解析失败的K线，继续解析后面的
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
func (p *SinaProvider) GetLatestQuote(ctx context.Context, stockCode string) (*Quote, error) {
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
// 新浪不提供官方批量报价接口，回退为逐只获取
func (p *SinaProvider) GetBatchQuotes(ctx context.Context, codes []string) ([]BatchQuote, error) {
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

// GetBatchValuations 返回空（新浪不提供估值接口）
func (p *SinaProvider) GetBatchValuations(ctx context.Context, thscodes []string) ([]ValuationSnapshot, error) {
	return nil, nil
}

// GetBatchKLines 返回空（新浪不提供批量K线接口）
func (p *SinaProvider) GetBatchKLines(ctx context.Context, thscodes []string, interval string, startMs, endMs int64) ([]BatchKLine, error) {
	return nil, nil
}

// toSinaSymbol 根据股票代码生成新浪财经symbol参数
// 沪市（60/68开头）→ sh{code}，深市（00/30开头）→ sz{code}
func toSinaSymbol(code string) string {
	if strings.HasPrefix(code, "60") || strings.HasPrefix(code, "68") {
		return "sh" + code
	}
	return "sz" + code
}

// parseSinaKLine 解析新浪单根K线数据
func parseSinaKLine(item sinaKLine) (KLine, error) {
	t, err := time.Parse("2006-01-02", strings.TrimSpace(item.Day))
	if err != nil {
		return KLine{}, fmt.Errorf("parse date failed: %w", err)
	}

	open, _ := strconv.ParseFloat(strings.TrimSpace(item.Open), 64)
	high, _ := strconv.ParseFloat(strings.TrimSpace(item.High), 64)
	low, _ := strconv.ParseFloat(strings.TrimSpace(item.Low), 64)
	close_, _ := strconv.ParseFloat(strings.TrimSpace(item.Close), 64)

	// volume 单位是"股"，用 ParseFloat 解析后转 int64
	var volume int64
	if v, err := strconv.ParseFloat(strings.TrimSpace(item.Volume), 64); err == nil {
		volume = int64(v)
	}

	return KLine{
		Time:   t,
		Open:   open,
		High:   high,
		Low:    low,
		Close:  close_,
		Volume: volume,
	}, nil
}

// Ensure interface compliance
var _ MarketDataService = (*SinaProvider)(nil)
