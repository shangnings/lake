package service

import (
	"context"

	"github.com/shangnings/lake/internal/domain/entity"
)

// ExecutionProvider 执行器接口 — 可切换模拟执行与真实 Broker 执行
type ExecutionProvider interface {
	// PlaceOrder 执行下单
	PlaceOrder(ctx context.Context, account *entity.SimAccount, order *entity.SimOrder) error
	// CancelOrder 撤单
	CancelOrder(ctx context.Context, order *entity.SimOrder) error
}
