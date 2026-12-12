package market_data

import (
	"context"
	"encoding/json"
	"fmt"
	persistence "github.com/shangnings/lake/internal/infrastructure/persistence"
)

// NewFromDB 从DB读取活跃Provider并创建对应市场数据实现
func NewFromDB(ctx context.Context, repo persistence.ProviderRepository) (MarketDataService, error) {
	p, err := repo.GetActive(ctx)
	if err != nil {
		return nil, fmt.Errorf("无活跃数据源: %w", err)
	}

	var cfg map[string]interface{}
	if p.Config != "" {
		if err := json.Unmarshal([]byte(p.Config), &cfg); err != nil {
			return nil, fmt.Errorf("解析配置失败: %w", err)
		}
	}

	switch p.Name {
	case "tickflow":
		apiKey, _ := cfg["api_key"].(string)
		if apiKey == "" {
			return nil, fmt.Errorf("TickFlow 未配置 API Key")
		}
		return NewTickFlowProvider(apiKey), nil
	case "sina":
		return NewSinaProvider(), nil
	case "snowball":
		token, _ := cfg["token"].(string)
		if token == "" {
			return nil, fmt.Errorf("雪球未配置 token")
		}
		return NewSnowballProvider(token), nil
	case "eastmoney":
		return NewEastMoneyProvider(), nil
	case "akshare":
		return NewAKShareProvider(), nil
	case "tonghuashun":
		apiKey, _ := cfg["api_key"].(string)
		if apiKey == "" {
			return nil, fmt.Errorf("同花顺未配置 API Key")
		}
		return NewTongHuaShunProvider(apiKey), nil
	default:
		return nil, fmt.Errorf("不支持的数据源: %s", p.Name)
	}
}
