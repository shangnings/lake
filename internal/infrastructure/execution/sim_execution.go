package execution

import (
	"context"

	"github.com/shangnings/lake/internal/domain/entity"
	"github.com/shangnings/lake/internal/domain/service"
	market_data "github.com/shangnings/lake/internal/infrastructure/market_data"
)

// SimExecution 模拟执行器 — 模拟撮合成交，不操作真实交易系统
type SimExecution struct {
	marketDataSvc market_data.MarketDataService
}

func NewSimExecution(marketDataSvc market_data.MarketDataService) *SimExecution {
	return &SimExecution{marketDataSvc: marketDataSvc}
}

// PlaceOrder 执行下单（模拟）
func (e *SimExecution) PlaceOrder(ctx context.Context, account *entity.SimAccount, order *entity.SimOrder) error {
	// 模拟执行器只做执行动作，不做 DB 持久化
	// 持久化由 SimTradingService 统一处理
	return nil
}

// CancelOrder 撤单（模拟）
func (e *SimExecution) CancelOrder(ctx context.Context, order *entity.SimOrder) error {
	// 模拟撤单：直接返回成功
	return nil
}

// Ensure interface compliance
var _ service.ExecutionProvider = (*SimExecution)(nil)
