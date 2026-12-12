package service

import (
	"context"

	"github.com/shangnings/lake/internal/domain/entity"
	"github.com/shangnings/lake/internal/domain/value_object"
	"github.com/shangnings/lake/internal/infrastructure/market_data"
	"github.com/shangnings/lake/internal/infrastructure/strategy"
	persistence "github.com/shangnings/lake/internal/infrastructure/persistence"
)

type StrategyService struct {
	repo persistence.StrategyRepository
}

func NewStrategyService(repo persistence.StrategyRepository) *StrategyService {
	return &StrategyService{repo: repo}
}

func (s *StrategyService) List(ctx context.Context) ([]*entity.Strategy, error) {
	return s.repo.GetAll(ctx)
}

func (s *StrategyService) GetByID(ctx context.Context, id uint) (*entity.Strategy, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *StrategyService) Create(ctx context.Context, strategy *entity.Strategy) error {
	return s.repo.Create(ctx, strategy)
}

func (s *StrategyService) Update(ctx context.Context, strategy *entity.Strategy) error {
	return s.repo.Update(ctx, strategy)
}

// LoadFromDB 从 DB 读取策略配置并注册到 StrategyRegistry
func (s *StrategyService) LoadFromDB(ctx context.Context, marketDataSvc market_data.MarketDataService) (*value_object.StrategyRegistry, error) {
	strategies, err := s.repo.GetAllActive(ctx)
	if err != nil {
		return nil, err
	}
	registry := value_object.NewStrategyRegistry()
	for _, st := range strategies {
		switch st.Code {
		case "momentum":
			registry.Register(st.Code, strategy.NewMomentumStrategy(marketDataSvc, st.ConfigJSON))
		case "breakout":
			registry.Register(st.Code, strategy.NewBreakoutStrategy(marketDataSvc, st.ConfigJSON))
		case "reversal":
			registry.Register(st.Code, strategy.NewReversalStrategy(marketDataSvc, st.ConfigJSON))
		case "shadow_line":
			registry.Register(st.Code, strategy.NewShadowLineStrategy(marketDataSvc, st.ConfigJSON))
		case "golden_needle":
			registry.Register(st.Code, strategy.NewGoldenNeedleStrategy(marketDataSvc, st.ConfigJSON))
		case "macd_divergence":
			registry.Register(st.Code, strategy.NewMACDDivergenceStrategy(marketDataSvc, st.ConfigJSON))
		case "simple_volume_spike":
			registry.Register(st.Code, strategy.NewVolumeSpikeStrategy(marketDataSvc, st.ConfigJSON))
		}
	}
	return registry, nil
}
