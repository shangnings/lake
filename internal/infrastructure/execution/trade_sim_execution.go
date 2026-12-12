package execution

import (
	"context"

	"github.com/shangnings/lake/internal/domain/entity"
	market_data "github.com/shangnings/lake/internal/infrastructure/market_data"
)

// TradeExecutionProvider 交易中心执行器接口
type TradeExecutionProvider interface {
	PlaceOrder(ctx context.Context, account *entity.TradeAccount, order *entity.TradeOrder) error
	CancelOrder(ctx context.Context, order *entity.TradeOrder) error
}

// TradeSimExecution 交易中心模拟执行器
type TradeSimExecution struct {
	marketDataSvc market_data.MarketDataService
}

func NewTradeSimExecution(marketDataSvc market_data.MarketDataService) *TradeSimExecution {
	return &TradeSimExecution{marketDataSvc: marketDataSvc}
}

func (e *TradeSimExecution) PlaceOrder(ctx context.Context, account *entity.TradeAccount, order *entity.TradeOrder) error {
	// 模拟执行器只做执行动作，不做 DB 持久化
	return nil
}

func (e *TradeSimExecution) CancelOrder(ctx context.Context, order *entity.TradeOrder) error {
	return nil
}
