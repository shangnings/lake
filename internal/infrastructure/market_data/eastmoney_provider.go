package market_data

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// eastMoneyResponse 东方财富API返回结构
type eastMoneyResponse struct {
	Data struct {
		Klines []string `json:"klines"`
	} `json:"data"`
}

// EastMoneyProvider 东方财富行情数据提供者
type EastMoneyProvider struct {
	client  *http.Client
	baseURL string
}

// NewEastMoneyProvider 创建东方财富行情数据提供者
func NewEastMoneyProvider() *EastMoneyProvider {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.ForceAttemptHTTP2 = false
	transport.TLSClientConfig = &tls.Config{NextProtos: []string{"http/1.1"}}
	return &EastMoneyProvider{
		client: &http.Client{
			Timeout:   30 * time.Second,
			Transport: transport,
		},
		baseURL: "https://push2his.eastmoney.com/api/qt/stock/kline/get",
	}
}

// GetKLine 获取股票K线数据
func (p *EastMoneyProvider) GetKLine(ctx context.Context, stockCode string, days int) ([]KLine, error) {
	return p.getKLine(ctx, stockCode, days, "101", "forward")
}

// GetKLineByPeriod 获取指定周期的K线。
// 东方财富 klt: 1/5/15/30/60 分钟，101 日线。
func (p *EastMoneyProvider) GetKLineByPeriod(
	ctx context.Context,
	stockCode string,
	period string,
	limit int,
	adjust string,
) ([]KLine, error) {
	kltByPeriod := map[string]string{
		"1min":  "1",
		"5min":  "5",
		"15min": "15",
		"30min": "30",
		"60min": "60",
		"day":   "101",
	}
	klt, ok := kltByPeriod[period]
	if !ok {
		return nil, fmt.Errorf("unsupported kline period: %s", period)
	}
	return p.getKLine(ctx, stockCode, limit, klt, adjust)
}

func (p *EastMoneyProvider) getKLine(
	ctx context.Context,
	stockCode string,
	limit int,
	klt string,
	adjust string,
) ([]KLine, error) {
	// 提取纯代码，去掉 .SH/.SZ 后缀
	code := extractCode(stockCode)
	if code == "" {
		return nil, fmt.Errorf("invalid stock code: %s", stockCode)
	}

	secID := toSecID(code)
	fqtByAdjust := map[string]string{
		"none":     "0",
		"forward":  "1",
		"backward": "2",
	}
	fqt := fqtByAdjust[adjust]
	if fqt == "" {
		fqt = "1"
	}

	// 构建请求URL
	reqURL := fmt.Sprintf("%s?secid=%s&fields1=f1,f2,f3&fields2=f51,f52,f53,f54,f55,f56,f57,f58,f59,f60,f61&klt=%s&fqt=%s&end=20500101&lmt=%d",
		p.baseURL, secID, klt, fqt, limit)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return nil, fmt.Errorf("create request failed: %w", err)
	}

	// 设置请求头，模拟浏览器行为
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")
	req.Header.Set("Referer", "https://quote.eastmoney.com/")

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

	var apiResp eastMoneyResponse
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return nil, fmt.Errorf("parse JSON failed: %w", err)
	}

	if apiResp.Data.Klines == nil {
		return nil, fmt.Errorf("no kline data for stock %s", stockCode)
	}

	klines := make([]KLine, 0, len(apiResp.Data.Klines))
	for _, line := range apiResp.Data.Klines {
		k, err := parseKLineString(line)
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

// GetLatestQuote 获取股票最新报价
// 文档地址: https://quote.eastmoney.com/ (东方财富 push2 API，价格单位为分)
func (p *EastMoneyProvider) GetLatestQuote(ctx context.Context, stockCode string) (*Quote, error) {
	code := extractCode(stockCode)
	if code == "" {
		return nil, fmt.Errorf("invalid stock code: %s", stockCode)
	}

	secID := toSecID(code)
	url := fmt.Sprintf("https://push2.eastmoney.com/api/qt/stock/get?secid=%s&fields=f43,f44,f45,f46,f47,f48,f50,f57,f58,f170,f171", secID)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("create request failed: %w", err)
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")
	req.Header.Set("Referer", "https://quote.eastmoney.com/")

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response failed: %w", err)
	}

	var result struct {
		Data struct {
			F43 float64 `json:"f43"` // 最新价（单位：分）
			F44 float64 `json:"f44"` // 最高
			F45 float64 `json:"f45"` // 最低
			F46 float64 `json:"f46"` // 开盘
			F47 float64 `json:"f47"` // 成交量
			F48 float64 `json:"f48"` // 成交额
			F50 float64 `json:"f50"` // 量比
			F57 string  `json:"f57"` // 代码
			F58 string  `json:"f58"` // 名称
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("parse failed: %w", err)
	}
	if result.Data.F43 == 0 {
		return nil, fmt.Errorf("no quote data for %s", stockCode)
	}

	return &Quote{
		Code:    code,
		Name:    result.Data.F58,
		Current: result.Data.F43 / 100, // 分转元
		High:    result.Data.F44 / 100,
		Low:     result.Data.F45 / 100,
		Open:    result.Data.F46 / 100,
		Volume:  int64(result.Data.F47),
	}, nil
}

// GetBatchQuotes 批量获取多只股票行情快照
// 东方财富 push2 支持在单个请求中通过 codes 参数获取多只股票（注意：非官方文档，需根据实际测试）
// 若东方财富不提供真正的批量接口，此处回退为循环调用单只接口
func (p *EastMoneyProvider) GetBatchQuotes(ctx context.Context, codes []string) ([]BatchQuote, error) {
	if len(codes) == 0 {
		return nil, nil
	}

	normalized := normalizeAndDedup(codes)
	results := make([]BatchQuote, 0, len(normalized))

	// 回退策略：逐只获取（东方财富没有官方文档的批量报价接口）
	for _, code := range normalized {
		quote, err := p.GetLatestQuote(ctx, code)
		if err != nil {
			results = append(results, BatchQuote{ThsCode: code, Success: false})
			continue
		}
		results = append(results, BatchQuote{
			ThsCode:  code,
			Ticker:   quote.Code,
			Name:     quote.Name,
			Current:  quote.Current,
			Percent:  quote.Percent,
			High:     quote.High,
			Low:      quote.Low,
			Open:     quote.Open,
			Volume:   quote.Volume,
			Turnover: quote.Amount,
			Success:  true,
		})
	}

	return results, nil
}

// GetBatchValuations 批量获取股票估值快照
// 东方财富没有官方批量估值接口，返回空（调用方可选择其他 provider）
func (p *EastMoneyProvider) GetBatchValuations(ctx context.Context, thscodes []string) ([]ValuationSnapshot, error) {
	return nil, nil
}

// GetBatchKLines 批量获取股票历史K线
// 东方财富不提供官方批量K线接口，返回空（调用方可选择其他 provider）
func (p *EastMoneyProvider) GetBatchKLines(ctx context.Context, thscodes []string, interval string, startMs, endMs int64) ([]BatchKLine, error) {
	return nil, nil
}

// extractCode 从股票代码中提取纯数字代码
// 输入格式: "600519.SH" 或 "600519"
func extractCode(stockCode string) string {
	code := strings.TrimSpace(stockCode)
	if idx := strings.Index(code, "."); idx > 0 {
		code = code[:idx]
	}
	if len(code) < 6 {
		return ""
	}
	return code
}

// toSecID 根据股票代码生成东方财富secid参数
//
//	沪市（60/68开头）：secid=1.代码
//	深市（00/30开头）：secid=0.代码
//	北交所（8开头）：secid=0.代码
func toSecID(code string) string {
	if strings.HasPrefix(code, "60") || strings.HasPrefix(code, "68") {
		return fmt.Sprintf("1.%s", code)
	}
	// 00, 30, 8开头 -> 深市/北交所
	return fmt.Sprintf("0.%s", code)
}

// parseKLineString 解析东方财富K线字符串
//
//	格式: "2025-01-01,open,close,high,low,volume,amount,amplitude,change_ratio,change_amount,turnover_rate"
//	fields2映射: f51=日期, f52=开盘, f53=收盘, f54=最高, f55=最低, f56=成交量, f57=成交额
func parseKLineString(line string) (KLine, error) {
	parts := strings.Split(line, ",")
	if len(parts) < 7 {
		return KLine{}, fmt.Errorf("invalid kline data: %s", line)
	}

	// 解析日期。分钟K线格式为 "YYYY-MM-DD HH:mm"。
	dateText := strings.TrimSpace(parts[0])
	layout := "2006-01-02"
	if len(dateText) > len(layout) {
		layout = "2006-01-02 15:04"
	}
	t, err := time.ParseInLocation(layout, dateText, time.FixedZone("CST", 8*3600))
	if err != nil {
		return KLine{}, fmt.Errorf("parse date failed: %w", err)
	}

	open, _ := strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
	close_, _ := strconv.ParseFloat(strings.TrimSpace(parts[2]), 64)
	high, _ := strconv.ParseFloat(strings.TrimSpace(parts[3]), 64)
	low, _ := strconv.ParseFloat(strings.TrimSpace(parts[4]), 64)
	volumeStr := strings.TrimSpace(parts[5])
	var volume int64
	if v, err := strconv.ParseFloat(volumeStr, 64); err == nil {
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
var _ MarketDataService = (*EastMoneyProvider)(nil)
