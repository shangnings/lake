package seed

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/shangnings/lake/internal/domain/entity"
	"gorm.io/gorm"
)

// SectorListItem 同花顺板块接口返回的板块项
type SectorListItem struct {
	ThsCode  string `json:"thscode"`
	Name     string `json:"name"`
	Code     string `json:"code"`
	ParentID int    `json:"parent_id"`
	Level    int    `json:"level"`
}

// SectorListResponse 板块列表接口响应
type SectorListResponse struct {
	Code int                 `json:"code"`
	Msg  string              `json:"message"`
	Data struct {
		Item []SectorListItem `json:"item"`
	} `json:"data"`
}

// UpdateSectors 更新板块数据：调用同花顺接口获取全量板块并替换
func UpdateSectors(db *gorm.DB, fuyaoAPIKey, baseURL string) (int, error) {
	if fuyaoAPIKey == "" {
		return 0, fmt.Errorf("同花顺 API Key 未配置")
	}

	// 调用同花顺板块列表接口
	sectors, err := fetchTHSSectors(fuyaoAPIKey, baseURL)
	if err != nil {
		return 0, fmt.Errorf("获取同花顺板块数据失败: %w", err)
	}

	if len(sectors) == 0 {
		return 0, fmt.Errorf("未获取到板块数据")
	}

	// 清空现有板块
	if err := db.Exec("DELETE FROM sector").Error; err != nil {
		return 0, fmt.Errorf("清空板块表失败: %w", err)
	}

	// 批量写入新板块
	newSectors := make([]entity.Sector, 0, len(sectors))
	for i, s := range sectors {
		sType := "concept"
		if s.Level == 1 {
			sType = "industry"
		}
		newSectors = append(newSectors, entity.Sector{
			Name:      s.Name,
			Code:      s.Code,
			Type:      sType,
			Status:    "active",
			SortOrder: i + 1,
		})
	}

	if err := db.CreateInBatches(&newSectors, 100).Error; err != nil {
		return 0, fmt.Errorf("写入板块数据失败: %w", err)
	}

	return len(newSectors), nil
}

// fetchTHSSectors 从同花顺获取板块列表
func fetchTHSSectors(apiKey, baseURL string) ([]SectorListItem, error) {
	// 同花顺板块列表接口: /api/meta/sectors/list
	reqURL := fmt.Sprintf("%s/api/meta/sectors/list", baseURL)

	client := &http.Client{Timeout: 30 * time.Second}
	req, err := http.NewRequest(http.MethodGet, reqURL, nil)
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %w", err)
	}
	req.Header.Set("X-api-key", apiKey)

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("网络请求失败: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}

	var apiResp SectorListResponse
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return nil, fmt.Errorf("解析JSON失败: %w", err)
	}

	if apiResp.Code != 0 {
		return nil, fmt.Errorf("同花顺接口错误: code=%d msg=%s", apiResp.Code, apiResp.Msg)
	}

	return apiResp.Data.Item, nil
}
