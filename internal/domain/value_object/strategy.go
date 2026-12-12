package value_object

import (
	"context"
)

// Strategy 策略接口
type Strategy interface {
	Name() string
	Version() string
	Execute(ctx context.Context, taskID uint64, stockIDs []string) ([]Result, error)
}

// Result 选股结果
type Result struct {
	StockCode         string
	StockName         string
	CalculationResult string
	PeriodMatch       string
	Score             float64
}

// StrategyRegistry 策略注册表
type StrategyRegistry struct {
	strategies map[string]Strategy
}

func NewStrategyRegistry() *StrategyRegistry {
	return &StrategyRegistry{strategies: make(map[string]Strategy)}
}

func (r *StrategyRegistry) Register(name string, s Strategy) {
	r.strategies[name] = s
}

func (r *StrategyRegistry) Get(name string) (Strategy, bool) {
	s, ok := r.strategies[name]
	return s, ok
}

func (r *StrategyRegistry) List() map[string]Strategy {
	return r.strategies
}
