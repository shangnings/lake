package seed

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/shangnings/lake/internal/domain/entity"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	defaultFuyaoBaseURL = "https://fuyao.aicubes.cn"
	stockListPageSize   = 10000
)

// StockSearchItem 同花顺标的代码表项
type StockSearchItem struct {
	ThsCode   string `json:"thscode"`
	Ticker    string `json:"ticker"`
	Name      string `json:"name"`
	Exchange  string `json:"exchange"`
	AssetType string `json:"asset_type"`
	ListDate  string `json:"list_date"`
}

// StockSearchResponse 标的代码表接口响应
type StockSearchResponse struct {
	Code int    `json:"code"`
	Msg  string `json:"message"`
	Data struct {
		Timestamp int64             `json:"timestamp"`
		Item      []StockSearchItem `json:"item"`
	} `json:"data"`
}

// UpdateStocks 从同花顺代码表获取全量 A 股并替换数据库
func UpdateStocks(db *gorm.DB, fuyaoAPIKey, baseURL string) (int, error) {
	if fuyaoAPIKey == "" {
		return 0, fmt.Errorf("同花顺 API Key 未配置")
	}

	fmt.Println("正在从同花顺获取 A 股代码表...")
	stocks, err := fetchTHSStocks(fuyaoAPIKey, baseURL)
	if err != nil {
		return 0, fmt.Errorf("获取同花顺 A 股代码表失败: %w", err)
	}
	if len(stocks) == 0 {
		return 0, fmt.Errorf("未从同花顺获取到股票数据")
	}

	if err := db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("DELETE FROM stock").Error; err != nil {
			return fmt.Errorf("清空股票表失败: %w", err)
		}
		if err := createStockBatches(tx, stocks); err != nil {
			return fmt.Errorf("写入股票数据失败: %w", err)
		}
		return nil
	}); err != nil {
		return 0, err
	}
	if err := SeedIndicesFromSQL(db); err != nil {
		return len(stocks), fmt.Errorf("股票已更新，但指数初始化失败: %w", err)
	}

	return len(stocks), nil
}

// seedStockDirectory 在首次启动或历史数据缺少名称时同步完整 A 股代码表。
func seedStockDirectory(db *gorm.DB, fuyaoAPIKey string) error {
	var total int64
	if err := db.Model(&entity.Stock{}).Count(&total).Error; err != nil {
		return fmt.Errorf("统计股票数据失败: %w", err)
	}
	if total == 0 {
		fmt.Println("股票表为空，正在加载初始化 SQL 种子...")
		return SeedStocksFromSQL(db)
	}

	var missingNames int64
	if err := db.Model(&entity.Stock{}).
		Where("name IS NULL OR TRIM(name) = ''").
		Count(&missingNames).Error; err != nil {
		return fmt.Errorf("统计空股票名称失败: %w", err)
	}
	if missingNames == 0 {
		return nil
	}

	if fuyaoAPIKey == "" {
		if sqlErr := backfillStocksFromSQL(db); sqlErr == nil {
			return nil
		} else if precompiledErr := upsertPrecompiledStockNames(db); precompiledErr != nil {
			return fmt.Errorf("同花顺 API Key 未配置，补全股票名称失败: %w；内置兜底失败: %v", sqlErr, precompiledErr)
		}
		return fmt.Errorf("同花顺 API Key 未配置，仍有 %d 只股票缺少名称", missingNames)
	}

	stocks, err := fetchTHSStocks(fuyaoAPIKey, defaultFuyaoBaseURL)
	if err == nil {
		if err := db.Transaction(func(tx *gorm.DB) error {
			if err := upsertStockDirectory(tx, stocks); err != nil {
				return err
			}
			// 旧版初始化会按代码段生成大量空名称占位记录，补齐后一并清理。
			return tx.Where("name IS NULL OR TRIM(name) = ''").
				Delete(&entity.Stock{}).Error
		}); err != nil {
			return fmt.Errorf("同步 A 股代码表失败: %w", err)
		}
		return nil
	}

	// 远端暂时不可用时使用随应用发布的完整 SQL 代码表修复。
	fmt.Printf("获取 A 股代码表失败，尝试使用 SQL 种子修复: %v\n", err)
	if fallbackErr := backfillStocksFromSQL(db); fallbackErr == nil {
		return nil
	} else {
		if precompiledErr := upsertPrecompiledStockNames(db); precompiledErr != nil {
			return fmt.Errorf("获取 A 股代码表失败: %w；SQL 种子修复失败: %v；内置兜底失败: %v", err, fallbackErr, precompiledErr)
		}
	}
	return fmt.Errorf("获取 A 股代码表失败: %w", err)
}

// fetchTHSStocks 分页获取完整 A 股代码表并转换为股票实体。
func fetchTHSStocks(apiKey, baseURL string) ([]entity.Stock, error) {
	return fetchTHSStocksWithPageSize(apiKey, baseURL, stockListPageSize)
}

func fetchTHSStocksWithPageSize(apiKey, baseURL string, pageSize int) ([]entity.Stock, error) {
	client := &http.Client{Timeout: 60 * time.Second}
	return fetchTHSStocksWithClient(client, apiKey, baseURL, pageSize)
}

func fetchTHSStocksWithClient(client *http.Client, apiKey, baseURL string, pageSize int) ([]entity.Stock, error) {
	if pageSize <= 0 {
		return nil, fmt.Errorf("分页大小必须大于 0")
	}

	items, err := fetchTHSStockItems(client, apiKey, baseURL, pageSize)
	if err != nil {
		return nil, err
	}
	stocks := stockItemsToEntities(items)
	if len(stocks) == 0 {
		return nil, fmt.Errorf("代码表为空或没有有效的 A 股名称")
	}
	return stocks, nil
}

func fetchTHSStockItems(client *http.Client, apiKey, baseURL string, pageSize int) ([]StockSearchItem, error) {
	seen := make(map[string]struct{})
	allItems := make([]StockSearchItem, 0, pageSize)

	for offset := 0; ; offset += pageSize {
		items, err := fetchTHSStockPage(client, apiKey, baseURL, pageSize, offset)
		if err != nil {
			return nil, err
		}
		for _, item := range items {
			ticker := strings.TrimSpace(item.Ticker)
			if ticker == "" || strings.TrimSpace(item.Name) == "" {
				continue
			}
			if _, exists := seen[ticker]; exists {
				continue
			}
			seen[ticker] = struct{}{}
			allItems = append(allItems, item)
		}
		if len(items) < pageSize {
			break
		}
	}

	return allItems, nil
}

func fetchTHSStockPage(client *http.Client, apiKey, baseURL string, limit, offset int) ([]StockSearchItem, error) {
	reqURL, err := url.Parse(strings.TrimRight(baseURL, "/") + "/api/meta/tickers/list")
	if err != nil {
		return nil, fmt.Errorf("创建代码表请求地址失败: %w", err)
	}
	query := reqURL.Query()
	query.Set("asset_type", "a-share")
	query.Set("limit", fmt.Sprintf("%d", limit))
	query.Set("offset", fmt.Sprintf("%d", offset))
	reqURL.RawQuery = query.Encode()

	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, reqURL.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("创建代码表请求失败: %w", err)
	}
	req.Header.Set("X-api-key", apiKey)

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("请求 A 股代码表失败: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取 A 股代码表响应失败: %w", err)
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("A 股代码表接口 HTTP 状态异常: %s", resp.Status)
	}

	var apiResp StockSearchResponse
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return nil, fmt.Errorf("解析 A 股代码表响应失败: %w", err)
	}
	if apiResp.Code != 0 {
		return nil, fmt.Errorf("同花顺接口错误: code=%d msg=%s", apiResp.Code, apiResp.Msg)
	}
	return apiResp.Data.Item, nil
}

func stockItemsToEntities(items []StockSearchItem) []entity.Stock {
	stocks := make([]entity.Stock, 0, len(items))
	seen := make(map[string]struct{}, len(items))

	for _, item := range items {
		code := strings.TrimSpace(item.Ticker)
		name := strings.TrimSpace(item.Name)
		if code == "" || name == "" {
			continue
		}
		if item.AssetType != "" && item.AssetType != "a-share" {
			continue
		}
		if _, exists := seen[code]; exists {
			continue
		}
		seen[code] = struct{}{}

		exchange := resolveStockExchange(item.Exchange, item.ThsCode, code)
		fullCode := strings.TrimSpace(item.ThsCode)
		if fullCode == "" && exchange != "" {
			fullCode = code + "." + exchange
		}

		stocks = append(stocks, entity.Stock{
			Code:           code,
			FullCode:       fullCode,
			Name:           name,
			NameEn:         "",
			Region:         "CN",
			InstrumentType: "stock",
			Status:         "active",
			Market:         exchange,
			ListingDate:    parseListDate(item.ListDate),
		})
	}

	sort.Slice(stocks, func(i, j int) bool {
		return stocks[i].Code < stocks[j].Code
	})
	return stocks
}

func resolveStockExchange(exchange, thsCode, code string) string {
	normalized := strings.ToUpper(strings.TrimSpace(exchange))
	if normalized != "" {
		return normalized
	}
	if idx := strings.LastIndex(thsCode, "."); idx >= 0 && idx < len(thsCode)-1 {
		return strings.ToUpper(strings.TrimSpace(thsCode[idx+1:]))
	}
	if code == "" {
		return ""
	}
	switch code[0] {
	case '6', '5':
		return "SH"
	case '0', '1', '3':
		return "SZ"
	default:
		return "BJ"
	}
}

func createStockBatches(db *gorm.DB, stocks []entity.Stock) error {
	for i := 0; i < len(stocks); i += 500 {
		end := i + 500
		if end > len(stocks) {
			end = len(stocks)
		}
		if err := db.Create(stocks[i:end]).Error; err != nil {
			return err
		}
	}
	return nil
}

func upsertStockDirectory(db *gorm.DB, stocks []entity.Stock) error {
	if len(stocks) == 0 {
		return nil
	}

	return db.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "code"}},
		DoUpdates: clause.AssignmentColumns([]string{
			"full_code",
			"name",
			"region",
			"instrument_type",
			"listing_date",
			"status",
			"market",
		}),
	}).CreateInBatches(stocks, 500).Error
}

func upsertPrecompiledStockNames(db *gorm.DB) error {
	return upsertStockDirectory(db, SeedStocks())
}

// parseListDate 解析上市日期，兼容空值和异常长度的上游数据。
func parseListDate(listDate string) *time.Time {
	value := strings.TrimSpace(listDate)
	if len(value) > 10 {
		value = value[:10]
	}
	if value == "" {
		return nil
	}
	t, err := time.Parse("2006-01-02", value)
	if err != nil {
		return nil
	}
	return &t
}
