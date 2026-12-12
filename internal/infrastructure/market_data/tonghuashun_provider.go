package market_data

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// thsKLineResponse 同花顺历史K线API响应结构
// 文档地址: https://fuyao.aicubes.cn/docs/api-reference/prices/ (历史K线)
type thsKLineResponse struct {
	Code int          `json:"code"`
	Msg  string       `json:"message"`
	Data thsKLineData `json:"data"`
}

type thsKLineData struct {
	Timestamp int64          `json:"timestamp"`
	Item      []thsKLineItem `json:"item"`
}

type thsKLineItem struct {
	DateMs     int64   `json:"date_ms"`
	OpenPrice  float64 `json:"open_price"`
	HighPrice  float64 `json:"high_price"`
	LowPrice   float64 `json:"low_price"`
	ClosePrice float64 `json:"close_price"`
	Volume     float64 `json:"volume"`
	Turnover   float64 `json:"turnover"`
}

// thsSnapshotResponse 同花顺行情快照API响应结构
// 文档地址: https://fuyao.aicubes.cn/docs/api-reference/prices/ (行情快照)
type thsSnapshotResponse struct {
	Code int             `json:"code"`
	Msg  string          `json:"message"`
	Data thsSnapshotData `json:"data"`
}

type thsSnapshotData struct {
	Timestamp interface{}       `json:"timestamp"`
	Total     int               `json:"total"`
	Item      []thsSnapshotItem `json:"item"`
}

type thsSnapshotItem struct {
	ThsCode             string  `json:"thscode"`
	Ticker              string  `json:"ticker"`
	LastPrice           float64 `json:"last_price"`
	PriceChange         float64 `json:"price_change"`
	PriceChangeRatioPct float64 `json:"price_change_ratio_pct"`
	OpenPrice           float64 `json:"open_price"`
	HighPrice           float64 `json:"high_price"`
	LowPrice            float64 `json:"low_price"`
	PrevPrice           float64 `json:"prev_price"`
	Volume              float64 `json:"volume"`
	Turnover            float64 `json:"turnover"`
}

// thsBatchSnapshotResponse 同花顺批量行情快照响应
// 文档地址: https://fuyao.aicubes.cn/docs/api-reference/prices/ (行情快照 - 批量thscodes)
type thsBatchSnapshotResponse struct {
	Code int                  `json:"code"`
	Msg  string               `json:"message"`
	Data thsBatchSnapshotData `json:"data"`
}

type thsBatchSnapshotData struct {
	Timestamp interface{}       `json:"timestamp"`
	Total     int               `json:"total"`
	Item      []thsSnapshotItem `json:"item"`
}

// thsTickerSearchResponse 同花顺标的检索API响应结构
// 文档地址: https://fuyao.aicubes.cn/docs/api-reference/ticker-search/ (标的检索)
type thsTickerSearchResponse struct {
	Code int                 `json:"code"`
	Msg  string              `json:"message"`
	Data thsTickerSearchData `json:"data"`
}

type thsTickerSearchData struct {
	Timestamp int64           `json:"timestamp"`
	Item      []thsTickerItem `json:"item"`
}

type thsTickerItem struct {
	ThsCode   string `json:"thscode"`
	Ticker    string `json:"ticker"`
	Name      string `json:"name"`
	Exchange  string `json:"exchange"`
	AssetType string `json:"asset_type"`
	Currency  string `json:"currency"`
	ListDate  string `json:"list_date"`
}

// thsValuationResponse 同花顺估值快照API响应结构
// 文档地址: https://fuyao.aicubes.cn/docs/api-reference/valuations/ (估值快照)
type thsValuationResponse struct {
	Code int              `json:"code"`
	Msg  string           `json:"message"`
	Data thsValuationData `json:"data"`
}

type thsValuationData struct {
	Timestamp interface{}        `json:"timestamp"`
	Total     int                `json:"total"`
	Item      []thsValuationItem `json:"item"`
}

type thsValuationItem struct {
	ThsCode string  `json:"thscode"`
	Ticker  string  `json:"ticker"`
	Name    string  `json:"name"`
	PETTM   float64 `json:"pe_ttm"`
	PEMRQ   float64 `json:"pe_mrq"`
	PBMRQ   float64 `json:"pb_mrq"`
	PSTTM   float64 `json:"ps_ttm"`
	PCFTTM  float64 `json:"pcf_ttm"`
}

// thsHistoricalBatchResponse 同花顺批量历史K线API响应结构
// 文档地址: https://fuyao.aicubes.cn/docs/api-reference/prices/ (批量历史K线)
type thsHistoricalBatchResponse struct {
	Code int                    `json:"code"`
	Msg  string                 `json:"message"`
	Data thsHistoricalBatchData `json:"data"`
}

type thsHistoricalBatchData struct {
	Interval string                   `json:"interval"`
	Adjust   string                   `json:"adjust"`
	Item     []thsHistoricalBatchItem `json:"item"`
}

type thsHistoricalBatchItem struct {
	ThsCode   string         `json:"thscode"`
	Timestamp interface{}    `json:"timestamp"`
	Item      []thsKLineItem `json:"item"`
}

// TongHuaShunProvider 同花顺行情数据提供者
type TongHuaShunProvider struct {
	client  *http.Client
	apiKey  string
	baseURL string
}

// NewTongHuaShunProvider 创建同花顺行情数据提供者
func NewTongHuaShunProvider(apiKey string) *TongHuaShunProvider {
	return &TongHuaShunProvider{
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
		apiKey:  apiKey,
		baseURL: "https://fuyao.aicubes.cn",
	}
}

// GetKLine 获取股票K线数据
// 文档地址: https://fuyao.aicubes.cn/docs/api-reference/prices/ (历史K线)
// 接口: GET /api/a-share/prices/historical?thscode=...&interval=1d&start=...&end=...
func (p *TongHuaShunProvider) GetKLine(ctx context.Context, stockCode string, days int) ([]KLine, error) {
	if days <= 0 {
		days = 60
	}

	thscode := toThsCode(stockCode)
	if thscode == "" {
		return nil, fmt.Errorf("invalid stock code: %s", stockCode)
	}

	// 计算时间窗口
	now := time.Now()
	end := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.FixedZone("CST", 8*3600)).UnixMilli()
	start := end - int64(days)*24*60*60*1000

	endpoint := "a-share"
	adjustParam := "&adjust=forward"
	if isAShareIndexCode(thscode) {
		endpoint = "a-share-index"
		adjustParam = ""
		fiveYearFloor := end - int64(365*5-1)*24*60*60*1000
		if start < fiveYearFloor {
			start = fiveYearFloor
		}
	}

	reqURL := fmt.Sprintf("%s/api/%s/prices/historical?thscode=%s&interval=1d&start=%d&end=%d%s",
		p.baseURL, endpoint, thscode, start, end, adjustParam)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return nil, fmt.Errorf("create request failed: %w", err)
	}
	req.Header.Set("X-api-key", p.apiKey)

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response failed: %w", err)
	}

	var apiResp thsKLineResponse
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return nil, fmt.Errorf("parse JSON failed: %w", err)
	}

	if apiResp.Code != 0 {
		return nil, fmt.Errorf("ths API error code=%d msg=%s", apiResp.Code, apiResp.Msg)
	}

	if len(apiResp.Data.Item) == 0 {
		return nil, fmt.Errorf("no kline data for stock %s", stockCode)
	}

	klines := make([]KLine, 0, len(apiResp.Data.Item))
	for _, item := range apiResp.Data.Item {
		k := KLine{
			Time:   time.UnixMilli(item.DateMs),
			Open:   item.OpenPrice,
			High:   item.HighPrice,
			Low:    item.LowPrice,
			Close:  item.ClosePrice,
			Volume: int64(item.Volume),
		}
		klines = append(klines, k)
	}

	if len(klines) == 0 {
		return nil, fmt.Errorf("no valid kline data for stock %s", stockCode)
	}

	return klines, nil
}

// GetLatestQuote 获取股票最新报价
// 文档地址: https://fuyao.aicubes.cn/docs/api-reference/prices/ (行情快照 - 单只thscodes)
// 接口: GET /api/a-share/prices/snapshot?thscodes=600519.SH
func (p *TongHuaShunProvider) GetLatestQuote(ctx context.Context, stockCode string) (*Quote, error) {
	thscode := toThsCode(stockCode)
	if thscode == "" {
		return nil, fmt.Errorf("invalid stock code: %s", stockCode)
	}

	endpoint := "a-share"
	if isAShareIndexCode(thscode) {
		endpoint = "a-share-index"
	}
	reqURL := fmt.Sprintf("%s/api/%s/prices/snapshot?thscodes=%s", p.baseURL, endpoint, thscode)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return nil, fmt.Errorf("create request failed: %w", err)
	}
	req.Header.Set("X-api-key", p.apiKey)

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response failed: %w", err)
	}

	var apiResp thsSnapshotResponse
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return nil, fmt.Errorf("parse JSON failed: %w", err)
	}

	if apiResp.Code != 0 {
		return nil, fmt.Errorf("ths API error code=%d msg=%s", apiResp.Code, apiResp.Msg)
	}

	if len(apiResp.Data.Item) == 0 {
		return nil, fmt.Errorf("no quote data for stock %s", stockCode)
	}

	item := apiResp.Data.Item[0]
	return &Quote{
		Code:    stockCode,
		Name:    "", // 快照不返回名称，需配合 ticker search 接口
		Current: item.LastPrice,
		Percent: item.PriceChangeRatioPct,
		High:    item.HighPrice,
		Low:     item.LowPrice,
		Open:    item.OpenPrice,
		Volume:  int64(item.Volume),
		Amount:  item.Turnover,
	}, nil
}

// GetBatchQuotes 批量获取多只股票行情快照
// 文档地址: https://fuyao.aicubes.cn/docs/api-reference/prices/ (行情快照 - 批量thscodes)
// 接口: GET /api/a-share/prices/snapshot?thscodes=600519.SH,000001.SZ
// 说明: thscodes 逗号分隔，给定时忽略分页参数；单次最多100个代码
func (p *TongHuaShunProvider) GetBatchQuotes(ctx context.Context, thscodes []string) ([]BatchQuote, error) {
	if len(thscodes) == 0 {
		return nil, nil
	}

	// 对输入进行去重和格式化处理
	normalized := normalizeAndDedup(thscodes)
	if len(normalized) == 0 {
		return nil, nil
	}

	// 同花顺快照接口支持逗号分隔的多只股票（最多100个代码）
	// 文档地址: https://fuyao.aicubes.cn/docs/api-reference/prices/
	reqURL := fmt.Sprintf("%s/api/a-share/prices/snapshot?thscodes=%s", p.baseURL, strings.Join(normalized, ","))

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return nil, fmt.Errorf("create request failed: %w", err)
	}
	req.Header.Set("X-api-key", p.apiKey)

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response failed: %w", err)
	}

	var apiResp thsBatchSnapshotResponse
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return nil, fmt.Errorf("parse JSON failed: %w", err)
	}

	if apiResp.Code != 0 {
		return nil, fmt.Errorf("ths API error code=%d msg=%s", apiResp.Code, apiResp.Msg)
	}

	// 按请求顺序构建结果（快照接口返回的 item 顺序可能与请求顺序不一致）
	result := make([]BatchQuote, 0, len(normalized))
	for _, code := range normalized {
		q := BatchQuote{ThsCode: code, Success: false}
		// 在响应中寻找匹配的股票
		for _, item := range apiResp.Data.Item {
			if item.ThsCode == code || item.Ticker == code {
				q = BatchQuote{
					ThsCode:   code,
					Ticker:    item.Ticker,
					Name:      item.Ticker, // 注意：快照不返回 name，此处用 ticker 占位
					Current:   item.LastPrice,
					Percent:   item.PriceChangeRatioPct,
					High:      item.HighPrice,
					Low:       item.LowPrice,
					Open:      item.OpenPrice,
					PrevPrice: item.PrevPrice,
					Volume:    int64(item.Volume),
					Turnover:  item.Turnover,
					Success:   true,
				}
				break
			}
		}
		result = append(result, q)
	}

	return result, nil
}

// GetBatchValuations 批量获取股票估值快照（PE/PB/PS/PCF）
// 文档地址: https://fuyao.aicubes.cn/docs/api-reference/valuations/
// 接口: GET /api/a-share/valuations/snapshot?thscodes=600519.SH,000001.SZ
// 说明: 一次请求默认最多100个代码，固定返回 PE_TTM, PE_MRV, PB_MRV, PS_TTM, PCF_TTM 五个指标
func (p *TongHuaShunProvider) GetBatchValuations(ctx context.Context, thscodes []string) ([]ValuationSnapshot, error) {
	if len(thscodes) == 0 {
		return nil, nil
	}

	normalized := normalizeAndDedup(thscodes)

	// 同花顺估值接口支持逗号分隔的多只股票（最多100个代码）
	// 文档地址: https://fuyao.aicubes.cn/docs/api-reference/valuations/
	reqURL := fmt.Sprintf("%s/api/a-share/valuations/snapshot?thscodes=%s", p.baseURL, strings.Join(normalized, ","))

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return nil, fmt.Errorf("create request failed: %w", err)
	}
	req.Header.Set("X-api-key", p.apiKey)

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response failed: %w", err)
	}

	var apiResp thsValuationResponse
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return nil, fmt.Errorf("parse JSON failed: %w", err)
	}

	if apiResp.Code != 0 {
		return nil, fmt.Errorf("ths API error code=%d msg=%s", apiResp.Code, apiResp.Msg)
	}

	// 按请求顺序构建结果
	result := make([]ValuationSnapshot, 0, len(normalized))
	for _, code := range normalized {
		v := ValuationSnapshot{ThsCode: code, Success: false}
		for _, item := range apiResp.Data.Item {
			if item.ThsCode == code || item.Ticker == code {
				v = ValuationSnapshot{
					ThsCode: code,
					Ticker:  item.Ticker,
					Name:    item.Name,
					PETTM:   item.PETTM,
					PEMRQ:   item.PEMRQ,
					PBMRQ:   item.PBMRQ,
					PSTTM:   item.PSTTM,
					PCFTTM:  item.PCFTTM,
					Success: true,
				}
				break
			}
		}
		result = append(result, v)
	}

	return result, nil
}

// GetBatchKLines 批量获取多只股票的历史K线
// 文档地址: https://fuyao.aicubes.cn/docs/api-reference/prices/ (批量历史K线)
// 接口: GET /api/a-share/prices/historical-batch?thscodes=...&interval=1d&start=...&end=...
// 说明: 单次最多10个代码，支持 1d/1w/1mo
func (p *TongHuaShunProvider) GetBatchKLines(ctx context.Context, thscodes []string, interval string, startMs, endMs int64) ([]BatchKLine, error) {
	if len(thscodes) == 0 {
		return nil, nil
	}

	normalized := normalizeAndDedup(thscodes)

	if interval == "" {
		interval = "1d"
	}

	// 同花顺批量历史K线接口，单次最多10个代码
	// 文档地址: https://fuyao.aicubes.cn/docs/api-reference/prices/
	reqURL := fmt.Sprintf("%s/api/a-share/prices/historical-batch?thscodes=%s&interval=%s&start=%d&end=%d",
		p.baseURL, strings.Join(normalized, ","), interval, startMs, endMs)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return nil, fmt.Errorf("create request failed: %w", err)
	}
	req.Header.Set("X-api-key", p.apiKey)

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response failed: %w", err)
	}

	var apiResp thsHistoricalBatchResponse
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return nil, fmt.Errorf("parse JSON failed: %w", err)
	}

	if apiResp.Code != 0 {
		return nil, fmt.Errorf("ths API error code=%d msg=%s", apiResp.Code, apiResp.Msg)
	}

	// 按请求顺序构建结果（接口保证按规范化代码首次出现顺序返回）
	result := make([]BatchKLine, 0, len(normalized))
	for _, code := range normalized {
		k := BatchKLine{ThsCode: code, Success: false}
		for _, item := range apiResp.Data.Item {
			if item.ThsCode == code {
				k.ThsCode = code
				if item.Timestamp != nil {
					ts, ok := item.Timestamp.(float64)
					if ok {
						t := int64(ts)
						k.Timestamp = &t
					} else {
						k.Timestamp = nil
					}
				}
				klines := make([]KLine, 0, len(item.Item))
				for _, kline := range item.Item {
					klines = append(klines, KLine{
						Time:   time.UnixMilli(kline.DateMs),
						Open:   kline.OpenPrice,
						High:   kline.HighPrice,
						Low:    kline.LowPrice,
						Close:  kline.ClosePrice,
						Volume: int64(kline.Volume),
					})
				}
				k.KLines = klines
				k.Success = true
				break
			}
		}
		result = append(result, k)
	}

	return result, nil
}

// GetStockName 通过标的检索接口获取股票名称
// 文档地址: https://fuyao.aicubes.cn/docs/api-reference/ticker-search/ (标的检索)
func (p *TongHuaShunProvider) GetStockName(ctx context.Context, stockCode string) (string, error) {
	code := extractCode(stockCode)
	if code == "" {
		return "", fmt.Errorf("invalid stock code: %s", stockCode)
	}
	queryCode := strings.TrimSpace(stockCode)
	assetType := "a-share"
	if isAShareIndexCode(toThsCode(stockCode)) {
		assetType = "a-share-index"
		queryCode = toThsCode(stockCode)
	}

	reqURL := fmt.Sprintf("%s/api/meta/tickers/search?q=%s&asset_type=%s&limit=1",
		p.baseURL, url.QueryEscape(queryCode), assetType)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return "", fmt.Errorf("create request failed: %w", err)
	}
	req.Header.Set("X-api-key", p.apiKey)

	resp, err := p.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("read response failed: %w", err)
	}

	var apiResp thsTickerSearchResponse
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return "", fmt.Errorf("parse JSON failed: %w", err)
	}

	if apiResp.Code != 0 {
		return "", fmt.Errorf("ths API error code=%d msg=%s", apiResp.Code, apiResp.Msg)
	}

	if len(apiResp.Data.Item) == 0 {
		return "", fmt.Errorf("stock not found: %s", stockCode)
	}

	return apiResp.Data.Item[0].Name, nil
}

// toThsCode 将股票代码转换为同花顺 thscode 格式
// 沪市（60/68开头）→ {code}.SH
// 深市（00/30开头）→ {code}.SZ
// 北交所（8开头）→ {code}.BJ
func toThsCode(stockCode string) string {
	raw := strings.ToUpper(strings.TrimSpace(stockCode))
	if raw == "" {
		return ""
	}
	if strings.HasSuffix(raw, ".SH") || strings.HasSuffix(raw, ".SZ") ||
		strings.HasSuffix(raw, ".BJ") || strings.HasSuffix(raw, ".TI") ||
		strings.HasSuffix(raw, ".CSI") {
		return raw
	}
	code := extractCode(raw)
	if code == "" {
		return ""
	}
	if strings.HasPrefix(code, "60") || strings.HasPrefix(code, "68") {
		return code + ".SH"
	}
	if strings.HasPrefix(code, "8") {
		return code + ".BJ"
	}
	// 00, 30开头 -> 深市
	return code + ".SZ"
}

var coreAShareIndexCodes = map[string]struct{}{
	"000001.SH":  {},
	"000016.SH":  {},
	"000300.SH":  {},
	"000510.CSI": {},
	"000688.SH":  {},
	"000852.SH":  {},
	"000905.SH":  {},
	"399001.SZ":  {},
	"399005.SZ":  {},
	"399006.SZ":  {},
	"399330.SZ":  {},
	"899050.BJ":  {},
}

func isAShareIndexCode(thscode string) bool {
	if strings.HasSuffix(thscode, ".TI") {
		return true
	}
	_, ok := coreAShareIndexCodes[thscode]
	return ok
}

// normalizeAndDedup 规范化并去重股票代码（大写、trim）
func normalizeAndDedup(codes []string) []string {
	seen := make(map[string]bool)
	result := make([]string, 0, len(codes))
	for _, code := range codes {
		c := strings.TrimSpace(strings.ToUpper(code))
		if c == "" {
			continue
		}
		if !seen[c] {
			seen[c] = true
			result = append(result, c)
		}
	}
	return result
}

// Ensure interface compliance
var _ MarketDataService = (*TongHuaShunProvider)(nil)
