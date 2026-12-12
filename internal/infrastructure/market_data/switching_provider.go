package market_data

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"

	persistence "github.com/shangnings/lake/internal/infrastructure/persistence"
)

// SwitchingProvider 支持运行时热切换的数据源包装器
type SwitchingProvider struct {
	mu       sync.RWMutex
	current  MarketDataService
	provider persistence.ProviderRepository
}

// NewSwitchingProvider 创建 SwitchingProvider，初始加载活跃数据源
func NewSwitchingProvider(ctx context.Context, providerRepo persistence.ProviderRepository) (*SwitchingProvider, error) {
	sp := &SwitchingProvider{
		provider: providerRepo,
	}
	if err := sp.Refresh(ctx); err != nil {
		return nil, err
	}
	return sp, nil
}

// NewSwitchingProviderWithDefault 用默认数据源创建 SwitchingProvider（用于初始化失败回退）
func NewSwitchingProviderWithDefault(current MarketDataService) *SwitchingProvider {
	return &SwitchingProvider{current: current}
}

// Refresh 从 DB 重新加载活跃数据源
func (sp *SwitchingProvider) Refresh(ctx context.Context) error {
	if sp.provider == nil {
		return fmt.Errorf("provider repository 未初始化")
	}
	provider, err := sp.provider.GetActive(ctx)
	if err != nil {
		return fmt.Errorf("无活跃数据源: %w", err)
	}

	var cfg map[string]interface{}
	if provider.Config != "" {
		if err := json.Unmarshal([]byte(provider.Config), &cfg); err != nil {
			return fmt.Errorf("解析配置失败: %w", err)
		}
	}

	var svc MarketDataService
	switch provider.Name {
	case "tickflow":
		apiKey, _ := cfg["api_key"].(string)
		if apiKey == "" {
			return fmt.Errorf("TickFlow 未配置 API Key")
		}
		svc = NewTickFlowProvider(apiKey)
	case "sina":
		svc = NewSinaProvider()
	case "snowball":
		token, _ := cfg["token"].(string)
		if token == "" {
			return fmt.Errorf("雪球未配置 token")
		}
		svc = NewSnowballProvider(token)
	case "eastmoney":
		svc = NewEastMoneyProvider()
	case "akshare":
		svc = NewAKShareProvider()
	case "tonghuashun":
		apiKey, _ := cfg["api_key"].(string)
		if apiKey == "" {
			return fmt.Errorf("同花顺未配置 API Key")
		}
		svc = NewTongHuaShunProvider(apiKey)
	default:
		return fmt.Errorf("不支持的数据源: %s", provider.Name)
	}

	sp.mu.Lock()
	sp.current = svc
	sp.mu.Unlock()
	return nil
}

// SetCurrent 直接设置当前数据源（用于初始化回退场景）
func (sp *SwitchingProvider) SetCurrent(svc MarketDataService) {
	sp.mu.Lock()
	sp.current = svc
	sp.mu.Unlock()
}

// GetCurrent 获取当前数据源
func (sp *SwitchingProvider) GetCurrent() MarketDataService {
	sp.mu.RLock()
	defer sp.mu.RUnlock()
	return sp.current
}

// GetKLine 委托给当前数据源
func (sp *SwitchingProvider) GetKLine(ctx context.Context, stockCode string, days int) ([]KLine, error) {
	svc := sp.GetCurrent()
	if svc == nil {
		return nil, fmt.Errorf("数据源未初始化")
	}
	return svc.GetKLine(ctx, stockCode, days)
}

// GetLatestQuote 委托给当前数据源
func (sp *SwitchingProvider) GetLatestQuote(ctx context.Context, stockCode string) (*Quote, error) {
	svc := sp.GetCurrent()
	if svc == nil {
		return nil, fmt.Errorf("数据源未初始化")
	}
	return svc.GetLatestQuote(ctx, stockCode)
}

// GetBatchQuotes 委托给当前数据源
func (sp *SwitchingProvider) GetBatchQuotes(ctx context.Context, thscodes []string) ([]BatchQuote, error) {
	svc := sp.GetCurrent()
	if svc == nil {
		return nil, fmt.Errorf("数据源未初始化")
	}
	return svc.GetBatchQuotes(ctx, thscodes)
}

// GetBatchValuations 委托给当前数据源
func (sp *SwitchingProvider) GetBatchValuations(ctx context.Context, thscodes []string) ([]ValuationSnapshot, error) {
	svc := sp.GetCurrent()
	if svc == nil {
		return nil, fmt.Errorf("数据源未初始化")
	}
	return svc.GetBatchValuations(ctx, thscodes)
}

// GetBatchKLines 委托给当前数据源
func (sp *SwitchingProvider) GetBatchKLines(ctx context.Context, thscodes []string, interval string, startMs, endMs int64) ([]BatchKLine, error) {
	svc := sp.GetCurrent()
	if svc == nil {
		return nil, fmt.Errorf("数据源未初始化")
	}
	return svc.GetBatchKLines(ctx, thscodes, interval, startMs, endMs)
}

// Ensure interface compliance
var _ MarketDataService = (*SwitchingProvider)(nil)
