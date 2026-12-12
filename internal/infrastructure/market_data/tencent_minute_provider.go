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

// TencentMinuteProvider 提供腾讯 A 股分钟 K 线。
type TencentMinuteProvider struct {
	client  *http.Client
	baseURL string
}

type tencentMinuteResponse struct {
	Code int `json:"code"`
	Data map[string]struct {
		M1  [][]interface{} `json:"m1"`
		M5  [][]interface{} `json:"m5"`
		M15 [][]interface{} `json:"m15"`
		M30 [][]interface{} `json:"m30"`
		M60 [][]interface{} `json:"m60"`
	} `json:"data"`
}

func NewTencentMinuteProvider() *TencentMinuteProvider {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.ForceAttemptHTTP2 = false
	transport.TLSClientConfig = &tls.Config{NextProtos: []string{"http/1.1"}}
	return &TencentMinuteProvider{
		client: &http.Client{
			Timeout:   20 * time.Second,
			Transport: transport,
		},
		baseURL: "https://ifzq.gtimg.cn/appstock/app/kline/mkline",
	}
}

func (p *TencentMinuteProvider) GetMinuteKLine(
	ctx context.Context,
	stockCode string,
	period string,
	limit int,
) ([]KLine, error) {
	fieldByPeriod := map[string]string{
		"1min":  "m1",
		"5min":  "m5",
		"15min": "m15",
		"30min": "m30",
		"60min": "m60",
	}
	field, ok := fieldByPeriod[period]
	if !ok {
		return nil, fmt.Errorf("unsupported minute period: %s", period)
	}

	code := extractCode(stockCode)
	if code == "" {
		return nil, fmt.Errorf("invalid stock code: %s", stockCode)
	}
	if limit <= 0 {
		limit = 200
	}

	symbol := toTencentSymbol(code)
	reqURL := fmt.Sprintf("%s?param=%s,%s,,%d", p.baseURL, symbol, field, limit)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return nil, fmt.Errorf("create request failed: %w", err)
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36")
	req.Header.Set("Referer", "https://gu.qq.com/")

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

	var apiResp tencentMinuteResponse
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return nil, fmt.Errorf("parse JSON failed: %w", err)
	}
	if apiResp.Code != 0 {
		return nil, fmt.Errorf("tencent API error code=%d", apiResp.Code)
	}

	payload, ok := apiResp.Data[symbol]
	if !ok {
		return nil, fmt.Errorf("no minute data for stock %s", stockCode)
	}

	var rows [][]interface{}
	switch field {
	case "m1":
		rows = payload.M1
	case "m5":
		rows = payload.M5
	case "m15":
		rows = payload.M15
	case "m30":
		rows = payload.M30
	case "m60":
		rows = payload.M60
	}
	if len(rows) == 0 {
		return nil, fmt.Errorf("no minute data for stock %s period %s", stockCode, period)
	}

	klines := make([]KLine, 0, len(rows))
	for _, row := range rows {
		kline, err := parseTencentMinuteRow(row)
		if err != nil {
			continue
		}
		klines = append(klines, kline)
	}
	if len(klines) == 0 {
		return nil, fmt.Errorf("no valid minute data for stock %s period %s", stockCode, period)
	}
	return klines, nil
}

func parseTencentMinuteRow(row []interface{}) (KLine, error) {
	if len(row) < 6 {
		return KLine{}, fmt.Errorf("invalid minute row")
	}
	timeText, ok := row[0].(string)
	if !ok {
		return KLine{}, fmt.Errorf("invalid minute timestamp")
	}
	parsedTime, err := time.ParseInLocation("200601021504", timeText, time.FixedZone("CST", 8*3600))
	if err != nil {
		return KLine{}, fmt.Errorf("parse minute timestamp failed: %w", err)
	}

	open, err := parseTencentNumber(row[1])
	if err != nil {
		return KLine{}, err
	}
	closePrice, err := parseTencentNumber(row[2])
	if err != nil {
		return KLine{}, err
	}
	high, err := parseTencentNumber(row[3])
	if err != nil {
		return KLine{}, err
	}
	low, err := parseTencentNumber(row[4])
	if err != nil {
		return KLine{}, err
	}
	volume, err := parseTencentNumber(row[5])
	if err != nil {
		return KLine{}, err
	}

	return KLine{
		Time:   parsedTime,
		Open:   open,
		High:   high,
		Low:    low,
		Close:  closePrice,
		Volume: int64(volume),
	}, nil
}

func parseTencentNumber(value interface{}) (float64, error) {
	switch typed := value.(type) {
	case float64:
		return typed, nil
	case string:
		number, err := strconv.ParseFloat(strings.TrimSpace(typed), 64)
		if err != nil {
			return 0, fmt.Errorf("parse number failed: %w", err)
		}
		return number, nil
	default:
		return 0, fmt.Errorf("unsupported number type %T", value)
	}
}

func toTencentSymbol(code string) string {
	if strings.HasPrefix(code, "6") || strings.HasPrefix(code, "68") {
		return "sh" + code
	}
	if strings.HasPrefix(code, "8") || strings.HasPrefix(code, "9") {
		return "bj" + code
	}
	return "sz" + code
}
