package service

import (
	"context"
	"fmt"

	"github.com/rs/zerolog/log"
	"github.com/shangnings/lake/internal/domain/entity"
	persistence "github.com/shangnings/lake/internal/infrastructure/persistence"
)

type AlertService struct {
	repo persistence.AlertRepository
}

func NewAlertService(repo persistence.AlertRepository) *AlertService {
	return &AlertService{repo: repo}
}

func (s *AlertService) Create(ctx context.Context, alert *entity.Alert) error {
	return s.repo.Create(ctx, alert)
}

func (s *AlertService) List(ctx context.Context, unreadOnly bool, limit int) ([]*entity.Alert, error) {
	return s.repo.GetAll(ctx, unreadOnly, limit)
}

func (s *AlertService) MarkRead(ctx context.Context, id uint) error {
	return s.repo.MarkRead(ctx, id)
}

func (s *AlertService) MarkAllRead(ctx context.Context) error {
	return s.repo.MarkAllRead(ctx)
}

func (s *AlertService) Delete(ctx context.Context, id uint) error {
	return s.repo.Delete(ctx, id)
}

func (s *AlertService) GetUnreadCount(ctx context.Context) (int64, error) {
	return s.repo.GetUnreadCount(ctx)
}

func (s *AlertService) StopLoss(ctx context.Context, source string, accountID uint, stockCode string, price float64, reason string) {
	alert := &entity.Alert{
		Type:   "stop_loss",
		Level:  "warning",
		Title:  fmt.Sprintf("止损提醒 - %s", stockCode),
		Source: source,
		Message: fmt.Sprintf("账户 #%d: %s 触发止损, 价格: %.2f, 原因: %s", accountID, stockCode, price, reason),
	}
	if err := s.repo.Create(ctx, alert); err != nil {
		log.Error().Err(err).Msg("[Alert] 创建止损告警失败")
	}
}

func (s *AlertService) TakeProfit(ctx context.Context, source string, accountID uint, stockCode string, price float64) {
	alert := &entity.Alert{
		Type:   "take_profit",
		Level:  "info",
		Title:  fmt.Sprintf("止盈提醒 - %s", stockCode),
		Source: source,
		Message: fmt.Sprintf("账户 #%d: %s 触发止盈, 价格: %.2f", accountID, stockCode, price),
	}
	if err := s.repo.Create(ctx, alert); err != nil {
		log.Error().Err(err).Msg("[Alert] 创建止盈告警失败")
	}
}

func (s *AlertService) TaskFailed(ctx context.Context, source string, taskName string, errMsg string) {
	alert := &entity.Alert{
		Type:   "task_failed",
		Level:  "error",
		Title:  fmt.Sprintf("任务失败 - %s", taskName),
		Source: source,
		Message: errMsg,
	}
	if err := s.repo.Create(ctx, alert); err != nil {
		log.Error().Err(err).Msg("[Alert] 创建任务失败告警失败")
	}
}
