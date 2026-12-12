package chanservice

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// ChanAnalysisResponse 缠论分析结果（与 controller 中的定义一致）
// 此处的定义仅用于 HTTP 响应解析，实际业务逻辑中仍使用 controller 中的结构体。
type ChanAnalysisResponse struct {
	StockCode    string         `json:"stock_code"`
	Period       string         `json:"period"`
	KLines       []KLineItem    `json:"klines"`
	BiList       []BiItem       `json:"bi_list"`
	ZhongshuList []ZhongshuItem `json:"zhongshu_list"`
	BSPList      []BSPItem      `json:"bsp_list"`
}

type KLineItem struct {
	Date     string  `json:"date"`
	DateMs   int64   `json:"date_ms"`
	Open     float64 `json:"open"`
	High     float64 `json:"high"`
	Low      float64 `json:"low"`
	Close    float64 `json:"close"`
	Volume   int64   `json:"volume"`
	Turnover float64 `json:"turnover,omitempty"`
}

type BiItem struct {
	Idx        int     `json:"idx"`
	StartIdx   int     `json:"start_idx"`
	EndIdx     int     `json:"end_idx"`
	StartPrice float64 `json:"start_price"`
	EndPrice   float64 `json:"end_price"`
	Dir        string  `json:"dir"`
	IsSure     bool    `json:"is_sure"`
}

type ZhongshuItem struct {
	Idx      int     `json:"idx"`
	High     float64 `json:"high"`
	Low      float64 `json:"low"`
	StartIdx int     `json:"start_idx"`
	EndIdx   int     `json:"end_idx"`
	BiCount  int     `json:"bi_count"`
}

type BSPItem struct {
	Idx    int     `json:"idx"`
	Type   string  `json:"type"`
	IsBuy  bool    `json:"is_buy"`
	Price  float64 `json:"price"`
	Date   string  `json:"date"`
	IsSure bool    `json:"is_sure"`
}

// Client 缠论服务 HTTP 客户端
type Client struct {
	baseURL  string
	timeout  time.Duration
	httpClient *http.Client
}

// NewClient 创建缠论服务客户端
func NewClient(baseURL string, timeout time.Duration) *Client {
	return &Client{
		baseURL:  baseURL,
		timeout:  timeout,
		httpClient: &http.Client{
			Timeout: timeout,
		},
	}
}

// Analyze 调用缠论分析服务
func (c *Client) Analyze(stockCode string, days int, adjust string) (*ChanAnalysisResponse, error) {
	url := fmt.Sprintf("%s/api/chan/analyze?stock_code=%s&days=%d&adjust=%s",
		c.baseURL, stockCode, days, adjust)

	resp, err := c.httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("chan service request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("chan service read body failed: %w", err)
	}

	// 检查错误响应
	if resp.StatusCode != http.StatusOK {
		var errResp map[string]string
		if err := json.Unmarshal(body, &errResp); err == nil {
			if msg, ok := errResp["detail"]; ok {
				return nil, fmt.Errorf("chan service error: %s", msg)
			}
		}
		return nil, fmt.Errorf("chan service returned status %d", resp.StatusCode)
	}

	var result ChanAnalysisResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("chan service parse response failed: %w", err)
	}

	return &result, nil
}
