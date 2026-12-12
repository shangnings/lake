package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/shangnings/lake/internal/domain/entity"
	market_data "github.com/shangnings/lake/internal/infrastructure/market_data"
	persistence "github.com/shangnings/lake/internal/infrastructure/persistence"
)

type ProviderService struct {
	repo persistence.ProviderRepository
}

func NewProviderService(repo persistence.ProviderRepository) *ProviderService {
	return &ProviderService{repo: repo}
}

func (s *ProviderService) List(ctx context.Context) ([]*entity.Provider, error) {
	return s.repo.GetAll(ctx)
}

func (s *ProviderService) GetByID(ctx context.Context, id uint) (*entity.Provider, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *ProviderService) GetActive(ctx context.Context) (*entity.Provider, error) {
	return s.repo.GetActive(ctx)
}

func (s *ProviderService) Create(ctx context.Context, p *entity.Provider) error {
	return s.repo.Create(ctx, p)
}

func (s *ProviderService) Update(ctx context.Context, p *entity.Provider) error {
	return s.repo.Update(ctx, p)
}

func (s *ProviderService) Delete(ctx context.Context, id uint) error {
	return s.repo.Delete(ctx, id)
}

// SetActive 设置指定 provider 为激活（同时停用其他所有 provider）
func (s *ProviderService) SetActive(ctx context.Context, id uint) error {
	if err := s.repo.DeactivateAll(ctx); err != nil {
		return err
	}
	p, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	p.IsActive = true
	return s.repo.Update(ctx, p)
}

// TestProviderResult 数据源测试结果
type TestProviderResult struct {
	Name      string  `json:"name"`
	Success   bool    `json:"success"`
	LatencyMs int64   `json:"latency_ms,omitempty"`
	Error     string  `json:"error,omitempty"`
	StockCode string  `json:"stock_code"`
	Price     float64 `json:"price,omitempty"`
}

// TestProvider 测试指定数据源是否可用
func (s *ProviderService) TestProvider(ctx context.Context, id uint) (*TestProviderResult, error) {
	p, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	var cfg map[string]interface{}
	if p.Config != "" {
		if err := json.Unmarshal([]byte(p.Config), &cfg); err != nil {
			cfg = make(map[string]interface{})
		}
	}

	var svc market_data.MarketDataService
	switch p.Name {
	case "tickflow":
		apiKey, _ := cfg["api_key"].(string)
		if apiKey == "" {
			return &TestProviderResult{Name: p.Name, Success: false, Error: "TickFlow 未配置 API Key", StockCode: "600519"}, nil
		}
		svc = market_data.NewTickFlowProvider(apiKey)
	case "sina":
		svc = market_data.NewSinaProvider()
	case "snowball":
		token, _ := cfg["token"].(string)
		if token == "" {
			return &TestProviderResult{Name: p.Name, Success: false, Error: "雪球未配置 token", StockCode: "600519"}, nil
		}
		svc = market_data.NewSnowballProvider(token)
	case "eastmoney":
		svc = market_data.NewEastMoneyProvider()
	case "akshare":
		svc = market_data.NewAKShareProvider()
	case "tonghuashun":
		apiKey, _ := cfg["api_key"].(string)
		if apiKey == "" {
			return &TestProviderResult{Name: p.Name, Success: false, Error: "同花顺未配置 API Key", StockCode: "600519"}, nil
		}
		svc = market_data.NewTongHuaShunProvider(apiKey)
	default:
		return &TestProviderResult{Name: p.Name, Success: false, Error: fmt.Sprintf("不支持的数据源: %s", p.Name), StockCode: "600519"}, nil
	}

	// 尝试获取K线数据
	start := time.Now()
	klines, err := svc.GetKLine(ctx, "600519", 5)
	latency := time.Since(start).Milliseconds()
	if err != nil {
		return &TestProviderResult{
			Name:      p.Name,
			Success:   false,
			Error:     err.Error(),
			StockCode: "600519",
			LatencyMs: latency,
		}, nil
	}
	if len(klines) == 0 {
		return &TestProviderResult{
			Name:      p.Name,
			Success:   false,
			Error:     "获取到空数据",
			StockCode: "600519",
			LatencyMs: latency,
		}, nil
	}
	return &TestProviderResult{
		Name:      p.Name,
		Success:   true,
		StockCode: "600519",
		Price:     klines[len(klines)-1].Close,
		LatencyMs: latency,
	}, nil
}
