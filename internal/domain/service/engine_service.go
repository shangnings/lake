package service

import (
	persistence "github.com/shangnings/lake/internal/infrastructure/persistence"
	"github.com/shangnings/lake/internal/domain/value_object"
)

type EngineService struct {
	taskRepo         persistence.TaskRepository
	stockRepo        persistence.StockRepository
	resultRepo       persistence.TaskResultRepository
	strategyRegistry *value_object.StrategyRegistry
}

func NewEngineService(
	taskRepo persistence.TaskRepository,
	stockRepo persistence.StockRepository,
	resultRepo persistence.TaskResultRepository,
	strategyRegistry *value_object.StrategyRegistry,
) *EngineService {
	return &EngineService{
		taskRepo:         taskRepo,
		stockRepo:        stockRepo,
		resultRepo:       resultRepo,
		strategyRegistry: strategyRegistry,
	}
}
