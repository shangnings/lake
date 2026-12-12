package controller

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/shangnings/lake/internal/infrastructure/market_data"
)

// KLine DTO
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

type KLineResponse struct {
	StockCode string      `json:"stock_code"`
	Period    string      `json:"period"`
	KLines    []KLineItem `json:"klines"`
}

// ChanAnalysis DTO
type BiItem struct {
	Idx        int     `json:"idx"`
	StartIdx   int     `json:"start_idx"`
	EndIdx     int     `json:"end_idx"`
	StartPrice float64 `json:"start_price"`
	EndPrice   float64 `json:"end_price"`
	Dir        string  `json:"dir"` // "up" or "down"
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

type ChanAnalysisResponse struct {
	StockCode    string         `json:"stock_code"`
	Period       string         `json:"period"`
	KLines       []KLineItem    `json:"klines"`
	BiList       []BiItem       `json:"bi_list"`
	ZhongshuList []ZhongshuItem `json:"zhongshu_list"`
	BSPList      []BSPItem      `json:"bsp_list"`
}

// KLineController K 线数据控制器
type KLineController struct {
	apiKey string
}

func NewKLineController(apiKey string) *KLineController {
	return &KLineController{apiKey: apiKey}
}

// GetKLine 获取 K 线数据
// GET /api/kline/:code?days=200&adjust=forward
func (c *KLineController) GetKLine(ctx *gin.Context) {
	code := ctx.Param("code")
	if code == "" {
		ctx.JSON(400, gin.H{"error": "stock code is required"})
		return
	}

	days := 200
	if d := ctx.Query("days"); d != "" {
		if n, err := strconv.Atoi(d); err == nil && n > 0 {
			days = n
		}
	}

	adjust := ctx.DefaultQuery("adjust", "forward")
	period := ctx.DefaultQuery("period", "day")
	if isMinuteKLinePeriod(period) {
		klines, err := market_data.NewTencentMinuteProvider().
			GetMinuteKLine(ctx.Request.Context(), code, period, days)
		if err != nil {
			klines, err = market_data.NewEastMoneyProvider().
				GetKLineByPeriod(ctx.Request.Context(), code, period, days, adjust)
		}
		if err != nil {
			ctx.JSON(500, gin.H{"error": fmt.Sprintf("fetch minute kline failed: %s", err.Error())})
			return
		}
		ctx.JSON(200, minuteKLineResponse(code, period, klines))
		return
	}

	// 调用 Python 脚本获取 K 线
	result, err := fetchKLineFromPython(code, days, adjust, c.apiKey)
	if err != nil {
		ctx.JSON(500, gin.H{"error": fmt.Sprintf("fetch kline failed: %s", err.Error())})
		return
	}

	ctx.JSON(200, result)
}

func isMinuteKLinePeriod(period string) bool {
	switch period {
	case "1min", "5min", "15min", "30min", "60min":
		return true
	default:
		return false
	}
}

func minuteKLineResponse(code, period string, klines []market_data.KLine) KLineResponse {
	items := make([]KLineItem, 0, len(klines))
	for _, kline := range klines {
		items = append(items, KLineItem{
			Date:   kline.Time.Format("2006-01-02 15:04"),
			DateMs: kline.Time.UnixMilli(),
			Open:   kline.Open,
			High:   kline.High,
			Low:    kline.Low,
			Close:  kline.Close,
			Volume: kline.Volume,
		})
	}
	return KLineResponse{
		StockCode: code,
		Period:    period,
		KLines:    items,
	}
}

// fetchKLineFromPython 调用 Python 脚本获取 K 线
func fetchKLineFromPython(code string, days int, adjust string, apiKey string) (KLineResponse, error) {
	var result KLineResponse

	scriptPath := getPythonScriptPath("fuyao_kline.py")

	// 使用 venv 中的 Python 3.11
	pythonPath := getPythonPath()

	cmd := exec.Command(pythonPath, scriptPath, code, strconv.Itoa(days), "--adjust", adjust)
	cmd.Env = append(cmd.Env, fmt.Sprintf("FUYAO_API_KEY=%s", apiKey))

	output, err := cmd.Output()
	if err != nil {
		return result, err
	}

	// 解析 JSON 输出
	type RawResponse struct {
		StockCode string      `json:"stock_code"`
		Period    string      `json:"period"`
		KLines    []KLineItem `json:"klines"`
	}

	var raw RawResponse
	if err := json.Unmarshal(output, &raw); err != nil {
		return result, err
	}

	result.StockCode = raw.StockCode
	result.Period = raw.Period
	result.KLines = raw.KLines

	return result, nil
}

// ChanController 缠论分析控制器
type ChanController struct {
	apiKey         string
	chanServiceURL string // Python 缠论服务地址（可为空，为空则使用 legacy 模式）
}

// NewChanController 创建缠论控制器
// 当 chanServiceURL 非空时，使用 HTTP 模式调用 Python 服务
// 当 chanServiceURL 为空时，使用 legacy 模式（exec.Command）
func NewChanController(apiKey string, chanServiceURL string) *ChanController {
	return &ChanController{
		apiKey:         apiKey,
		chanServiceURL: chanServiceURL,
	}
}

// GetAnalysis 获取缠论分析结果
// GET /api/chan/:code?days=250
func (c *ChanController) GetAnalysis(ctx *gin.Context) {
	code := ctx.Param("code")
	if code == "" {
		ctx.JSON(400, gin.H{"error": "stock code is required"})
		return
	}

	days := 250
	if d := ctx.Query("days"); d != "" {
		if n, err := strconv.Atoi(d); err == nil && n > 0 {
			days = n
		}
	}

	adjust := ctx.DefaultQuery("adjust", "forward")

	// 根据配置选择模式
	if c.chanServiceURL != "" {
		// HTTP 模式：调用 Python 服务
		result, err := c.fetchFromChanService(code, days, adjust)
		if err != nil {
			ctx.JSON(500, gin.H{"error": fmt.Sprintf("chan service failed: %s", err.Error())})
			return
		}
		ctx.JSON(200, result)
		return
	}

	// Legacy 模式：exec.Command
	result, err := fetchChanAnalysisFromPython(code, days, adjust, c.apiKey)
	if err != nil {
		ctx.JSON(500, gin.H{"error": fmt.Sprintf("chan analysis failed: %s", err.Error())})
		return
	}

	ctx.JSON(200, result)
}

// fetchFromChanService 通过 HTTP 调用 Python 缠论服务
func (c *ChanController) fetchFromChanService(code string, days int, adjust string) (ChanAnalysisResponse, error) {
	var result ChanAnalysisResponse

	url := fmt.Sprintf("%s/api/chan/analyze?stock_code=%s&days=%d&adjust=%s",
		c.chanServiceURL, code, days, adjust)

	httpClient := &http.Client{Timeout: 30 * time.Second}
	resp, err := httpClient.Get(url)
	if err != nil {
		return result, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return result, err
	}

	// 解析错误响应
	if resp.StatusCode != http.StatusOK {
		var errResp map[string]string
		if json.Unmarshal(body, &errResp) == nil {
			if msg, ok := errResp["detail"]; ok {
				return result, fmt.Errorf("chan service: %s", msg)
			}
		}
		return result, fmt.Errorf("status %d", resp.StatusCode)
	}

	var raw struct {
		StockCode    string         `json:"stock_code"`
		Period       string         `json:"period"`
		KLines       []KLineItem    `json:"klines"`
		BiList       []BiItem       `json:"bi_list"`
		ZhongshuList []ZhongshuItem `json:"zhongshu_list"`
		BSPList      []BSPItem      `json:"bsp_list"`
	}
	if err := json.Unmarshal(body, &raw); err != nil {
		return result, err
	}

	result.StockCode = raw.StockCode
	result.Period = raw.Period
	result.KLines = raw.KLines
	result.BiList = raw.BiList
	result.ZhongshuList = raw.ZhongshuList
	result.BSPList = raw.BSPList

	// 规范化 date_ms 为毫秒格式（chanpy 返回的是秒，需要转毫秒）
	for i := range result.KLines {
		if result.KLines[i].DateMs > 0 && result.KLines[i].DateMs < 1e12 {
			result.KLines[i].DateMs *= 1000
		}
	}

	return result, nil
}

// fetchChanAnalysisFromPython 调用 Python 脚本进行缠论分析（Legacy 模式）
func fetchChanAnalysisFromPython(code string, days int, adjust string, apiKey string) (ChanAnalysisResponse, error) {
	var result ChanAnalysisResponse

	scriptPath := getPythonScriptPath("chan_wrapper.py")

	// 使用 venv 中的 Python 3.11
	pythonPath := getPythonPath()

	cmd := exec.Command(pythonPath, scriptPath, "analyze", code, strconv.Itoa(days), "--adjust", adjust)
	cmd.Env = append(cmd.Env, fmt.Sprintf("FUYAO_API_KEY=%s", apiKey))

	output, err := cmd.Output()
	if err != nil {
		return result, err
	}

	// 解析 JSON 输出
	var raw struct {
		StockCode    string         `json:"stock_code"`
		Period       string         `json:"period"`
		KLines       []KLineItem    `json:"klines"`
		BiList       []BiItem       `json:"bi_list"`
		ZhongshuList []ZhongshuItem `json:"zhongshu_list"`
		BSPList      []BSPItem      `json:"bsp_list"`
	}
	if err := json.Unmarshal(output, &raw); err != nil {
		return result, err
	}

	result.StockCode = raw.StockCode
	result.Period = raw.Period
	result.KLines = raw.KLines
	result.BiList = raw.BiList
	result.ZhongshuList = raw.ZhongshuList
	result.BSPList = raw.BSPList

	// 规范化 date_ms 为毫秒格式（chanpy 返回的是秒，需要转毫秒）
	for i := range result.KLines {
		if result.KLines[i].DateMs > 0 && result.KLines[i].DateMs < 1e12 {
			result.KLines[i].DateMs *= 1000
		}
	}

	return result, nil
}

// getPythonScriptPath 获取 Python 脚本路径
func getPythonScriptPath(scriptName string) string {
	// 使用可执行文件所在目录来确定项目根目录
	exe, err := os.Executable()
	if err != nil {
		return fmt.Sprintf("tools/trading/%s", scriptName)
	}
	// exe 可能在 build/ 或 dist/ 目录中，向上查找
	dir := exe
	for i := 0; i < 5; i++ {
		testPath := fmt.Sprintf("%s/tools/trading/%s", dir, scriptName)
		if _, err := os.Stat(testPath); err == nil {
			return testPath
		}
		dir = filepath.Dir(dir)
	}
	// fallback
	return fmt.Sprintf("%s/tools/trading/%s", filepath.Dir(filepath.Dir(exe)), scriptName)
}

// getPythonPath 获取 venv 中的 Python 路径
func getPythonPath() string {
	exe, err := os.Executable()
	if err != nil {
		return "python3"
	}
	dir := exe
	for i := 0; i < 5; i++ {
		venvPython := fmt.Sprintf("%s/tools/trading/.venv/bin/python3", dir)
		if _, err := os.Stat(venvPython); err == nil {
			return venvPython
		}
		dir = filepath.Dir(dir)
	}
	return "python3"
}

// getProjectRoot 获取项目根目录（保留兼容）
func getProjectRoot() string {
	exe, err := os.Executable()
	if err != nil {
		return "."
	}
	dir := exe
	for i := 0; i < 5; i++ {
		testPath := fmt.Sprintf("%s/tools/trading", dir)
		if _, err := os.Stat(testPath); err == nil {
			return dir
		}
		dir = filepath.Dir(dir)
	}
	return "."
}
