package service

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/rs/zerolog/log"
	"github.com/shangnings/lake/internal/domain/entity"
	"github.com/shangnings/lake/internal/domain/value_object"
	market_data "github.com/shangnings/lake/internal/infrastructure/market_data"
	persistence "github.com/shangnings/lake/internal/infrastructure/persistence"
)

// BacktestService 回测服务
type BacktestService struct {
	taskRepo         persistence.BacktestTaskRepository
	signalRepo       persistence.BacktestSignalRepository
	stockRepo        persistence.StockRepository
	strategyRegistry *value_object.StrategyRegistry
	marketDataSvc    market_data.MarketDataService
}

// NewBacktestService 创建回测服务
func NewBacktestService(
	taskRepo persistence.BacktestTaskRepository,
	signalRepo persistence.BacktestSignalRepository,
	stockRepo persistence.StockRepository,
	strategyRegistry *value_object.StrategyRegistry,
	marketDataSvc market_data.MarketDataService,
) *BacktestService {
	return &BacktestService{
		taskRepo:         taskRepo,
		signalRepo:       signalRepo,
		stockRepo:        stockRepo,
		strategyRegistry: strategyRegistry,
		marketDataSvc:    marketDataSvc,
	}
}

// CreateTask 创建回测任务
func (s *BacktestService) CreateTask(ctx context.Context, task *entity.BacktestTask) error {
	task.Status = "pending"
	task.CreatedAt = time.Now()
	return s.taskRepo.Create(ctx, task)
}

// GetAllTasks 获取所有回测任务
func (s *BacktestService) GetAllTasks(ctx context.Context) ([]*entity.BacktestTask, error) {
	return s.taskRepo.GetAll(ctx)
}

// GetTaskByID 获取回测任务详情
func (s *BacktestService) GetTaskByID(ctx context.Context, id uint) (*entity.BacktestTask, error) {
	return s.taskRepo.GetByID(ctx, id)
}

// GetSignalsByTaskID 获取回测任务信号详情
func (s *BacktestService) GetSignalsByTaskID(ctx context.Context, taskID uint) ([]*entity.BacktestSignal, error) {
	return s.signalRepo.GetByTaskID(ctx, taskID)
}

// DeleteTask 删除回测任务
func (s *BacktestService) DeleteTask(ctx context.Context, id uint) error {
	_ = s.signalRepo.DeleteByTaskID(ctx, id)
	return s.taskRepo.Delete(ctx, id)
}

// RunTask 执行回测任务（同步）
func (s *BacktestService) RunTask(ctx context.Context, task *entity.BacktestTask) error {
	now := time.Now()
	task.Status = "running"
	task.StartedAt = &now
	if err := s.taskRepo.Update(ctx, task); err != nil {
		return fmt.Errorf("更新任务状态失败: %w", err)
	}

	if _, ok := s.strategyRegistry.Get(task.StrategyID); !ok {
		task.Status = "failed"
		completd := time.Now()
		task.CompletedAt = &completd
		task.ErrorMessage = fmt.Sprintf("策略 %s 未注册", task.StrategyID)
		_ = s.taskRepo.Update(ctx, task)
		return fmt.Errorf("策略 %s 未注册", task.StrategyID)
	}

	startDate, err := time.Parse("2006-01-02", task.StartDate)
	if err != nil {
		task.Status = "failed"
		completd := time.Now()
		task.CompletedAt = &completd
		task.ErrorMessage = fmt.Sprintf("解析开始日期失败: %v", err)
		_ = s.taskRepo.Update(ctx, task)
		return fmt.Errorf("解析开始日期失败: %w", err)
	}
	endDate, err := time.Parse("2006-01-02", task.EndDate)
	if err != nil {
		task.Status = "failed"
		completd := time.Now()
		task.CompletedAt = &completd
		task.ErrorMessage = fmt.Sprintf("解析结束日期失败: %v", err)
		_ = s.taskRepo.Update(ctx, task)
		return fmt.Errorf("解析结束日期失败: %w", err)
	}

	// 确定股票池
	stockPool := s.resolveStockPool(ctx, task.StockPool)
	if len(stockPool) == 0 {
		stockPool = defaultStockPool
	}
	if len(stockPool) > 100 {
		stockPool = stockPool[:100]
	}

	forwardDays := task.ForwardDays
	if forwardDays <= 0 {
		forwardDays = 5
	}
	maxKLines := task.MaxKLines
	if maxKLines <= 0 {
		maxKLines = 200
	}
	maxSignals := task.MaxSignals

	// 对所有股票预拉K线数据
	type stockData struct {
		code   string
		klines []market_data.KLine
	}

	var allData []stockData
	totalStocks := len(stockPool)

	for i, code := range stockPool {
		code = extractCode(code)
		if code == "" {
			continue
		}

		klines, err := s.marketDataSvc.GetKLine(ctx, code, maxKLines)
		if err != nil {
			log.Warn().Err(err).Str("code", code).Msg("获取K线数据失败")
			continue
		}

		if len(klines) < 60 {
			continue
		}

		klines = sortKLinesAsc(klines)
		allData = append(allData, stockData{code: code, klines: klines})

		if (i+1)%20 == 0 {
			log.Info().Int("progress", i+1).Int("total", totalStocks).Msg("回测数据拉取进度")
		}
	}

	if len(allData) == 0 {
		task.Status = "failed"
		completd := time.Now()
		task.CompletedAt = &completd
		task.ErrorMessage = "没有成功获取任何股票的K线数据"
		_ = s.taskRepo.Update(ctx, task)
		return fmt.Errorf("没有成功获取任何股票的K线数据")
	}

	log.Info().Int("stocks", len(allData)).Msg("开始回测")

	// 逐日回测
	var allSignals []*entity.BacktestSignal
	strategyID := task.StrategyID

	for _, sd := range allData {
		klines := sd.klines
		code := sd.code

		minBars := 60
		if len(klines) < minBars {
			continue
		}

		for t := minBars; t < len(klines)-forwardDays; t++ {
			tradeDate := klines[t].Time
			if tradeDate.Before(startDate) || tradeDate.After(endDate) {
				continue
			}

			history := klines[:t+1]
			score, _ := evaluateByStrategy(strategyID, history)
			if score <= 0 {
				continue
			}

			entryPrice := klines[t].Close
			exitPrice := klines[t+forwardDays].Close
			if entryPrice <= 0 {
				continue
			}

			returnPct := (exitPrice - entryPrice) / entryPrice * 100

			allSignals = append(allSignals, &entity.BacktestSignal{
				TaskID:     task.ID,
				SignalDate: tradeDate.Format("2006-01-02"),
				StockCode:  code,
				Score:      roundTo(score, 4),
				EntryPrice: roundTo(entryPrice, 2),
				ExitPrice:  roundTo(exitPrice, 2),
				ReturnPct:  roundTo(returnPct, 2),
				IsWin:      exitPrice > entryPrice,
			})

			if maxSignals > 0 && len(allSignals) >= maxSignals {
				goto done
			}
		}
	}
done:

	// 汇总统计
	task.TotalSignals = len(allSignals)
	if task.TotalSignals > 0 {
		for _, sig := range allSignals {
			if sig.IsWin {
				task.WinCount++
			} else {
				task.LoseCount++
			}
		}
		task.WinRate = float64(task.WinCount) / float64(task.TotalSignals) * 100

		totalReturn := 0.0
		for _, sig := range allSignals {
			totalReturn += sig.ReturnPct
		}
		task.AvgReturn = totalReturn / float64(task.TotalSignals)
		task.TotalReturn = totalReturn
		task.MaxDrawdown = calcMaxDrawdown(allSignals)
	}

	task.Status = "success"
	completedAt := time.Now()
	task.CompletedAt = &completedAt

	if err := s.taskRepo.Update(ctx, task); err != nil {
		return fmt.Errorf("更新任务结果失败: %w", err)
	}

	// 保存信号详情
	if len(allSignals) > 0 {
		if err := s.signalRepo.BatchCreate(ctx, allSignals); err != nil {
			return fmt.Errorf("保存信号详情失败: %w", err)
		}
	}

	return nil
}

// resolveStockPool 解析股票池
func (s *BacktestService) resolveStockPool(ctx context.Context, poolJSON string) []string {
	if poolJSON == "" || poolJSON == "[]" {
		return nil
	}
	var codes []string
	if err := json.Unmarshal([]byte(poolJSON), &codes); err != nil {
		return nil
	}
	return codes
}

// ---------------------------------------------------------------------------
// 公用函数
// ---------------------------------------------------------------------------

// defaultStockPool 默认A股池（沪深300成分股及主要龙头股）
var defaultStockPool = []string{
	"600519", "000858", "600036", "601318", "000333", "600276", "600887",
	"600900", "601166", "000001", "600030", "601398", "601939", "600028",
	"601857", "600585", "002415", "000725", "600104", "000651", "002304",
	"600690", "000002", "600016", "601328", "600000", "002142", "601288",
	"601668", "600048", "000069", "002007", "600196", "000538", "600809",
	"000568", "002714", "300750", "002475", "000063", "600703", "002230",
	"300124", "002241", "600309", "000100", "002236", "002456", "300433",
	"002352", "002602", "002466", "300059", "300498", "601012", "601899",
	"603259", "600745", "688981", "601728", "600941", "601225", "601088",
	"600438", "002129", "002371", "300274", "300760", "002812", "002920",
	"300015", "300122", "300347", "300413", "300450", "300661", "300782",
	"601766", "600031", "000157", "002050", "600150", "601989", "600893",
	"002013", "600760", "600862", "000768", "002179", "300699", "600118",
	"601985", "600011", "600023", "600025", "600886", "600795", "601985",
}

// extractCode 从股票代码中提取纯数字代码
func extractCode(stockCode string) string {
	code := strings.TrimSpace(stockCode)
	if idx := strings.Index(code, "."); idx > 0 {
		code = code[:idx]
	}
	if len(code) < 6 {
		return ""
	}
	return code[:6]
}

// sortKLinesAsc 按时间升序排列K线
func sortKLinesAsc(klines []market_data.KLine) []market_data.KLine {
	sorted := make([]market_data.KLine, len(klines))
	copy(sorted, klines)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Time.Before(sorted[j].Time)
	})
	return sorted
}

// ---------------------------------------------------------------------------
// 技术指标函数
// ---------------------------------------------------------------------------

func calcSMA(klines []market_data.KLine, period int) []float64 {
	if len(klines) < period {
		return nil
	}
	sma := make([]float64, len(klines))
	sum := 0.0
	for i := 0; i < len(klines); i++ {
		sum += klines[i].Close
		if i >= period-1 {
			if i >= period {
				sum -= klines[i-period].Close
			}
			sma[i] = sum / float64(period)
		} else {
			sma[i] = 0
		}
	}
	return sma
}

func calcRSI(klines []market_data.KLine, period int) []float64 {
	if len(klines) < period+1 {
		return nil
	}

	rsi := make([]float64, len(klines))
	gains := make([]float64, len(klines))
	losses := make([]float64, len(klines))
	for i := 1; i < len(klines); i++ {
		diff := klines[i].Close - klines[i-1].Close
		if diff > 0 {
			gains[i] = diff
		} else {
			losses[i] = -diff
		}
	}

	avgGain := 0.0
	avgLoss := 0.0
	for i := 1; i <= period; i++ {
		avgGain += gains[i]
		avgLoss += losses[i]
	}
	avgGain /= float64(period)
	avgLoss /= float64(period)

	if avgLoss == 0 {
		rsi[period] = 100
	} else {
		rs := avgGain / avgLoss
		rsi[period] = 100 - (100 / (1 + rs))
	}

	for i := period + 1; i < len(klines); i++ {
		avgGain = (avgGain*float64(period-1) + gains[i]) / float64(period)
		avgLoss = (avgLoss*float64(period-1) + losses[i]) / float64(period)
		if avgLoss == 0 {
			rsi[i] = 100
		} else {
			rs := avgGain / avgLoss
			rsi[i] = 100 - (100 / (1 + rs))
		}
	}

	return rsi
}

func avgVolume(klines []market_data.KLine, n int) float64 {
	if len(klines) < n {
		n = len(klines)
	}
	if n == 0 {
		return 0
	}
	sum := int64(0)
	for i := len(klines) - n; i < len(klines); i++ {
		sum += klines[i].Volume
	}
	return float64(sum) / float64(n)
}

func avgVolumeRange(klines []market_data.KLine, start, end int) float64 {
	if start < 0 || end <= start || start >= len(klines) {
		return 0
	}
	sum := int64(0)
	for i := start; i < end; i++ {
		sum += klines[i].Volume
	}
	return float64(sum) / float64(end-start)
}

func roundTo(f float64, places int) float64 {
	pow := 1.0
	for i := 0; i < places; i++ {
		pow *= 10
	}
	return float64(int(f*pow+0.5)) / pow
}

func calcEMA(klines []market_data.KLine, period int) []float64 {
	if len(klines) < 1 {
		return nil
	}
	multiplier := 2.0 / float64(period+1)
	ema := make([]float64, len(klines))
	ema[0] = klines[0].Close
	for i := 1; i < len(klines); i++ {
		ema[i] = (klines[i].Close-ema[i-1])*multiplier + ema[i-1]
	}
	return ema
}

func calcEMAFromValues(values []float64, period int) []float64 {
	if len(values) < 1 {
		return nil
	}
	multiplier := 2.0 / float64(period+1)
	ema := make([]float64, len(values))
	ema[0] = values[0]
	for i := 1; i < len(values); i++ {
		ema[i] = (values[i]-ema[i-1])*multiplier + ema[i-1]
	}
	return ema
}

func calcMACD(klines []market_data.KLine, fastPeriod, slowPeriod, signalPeriod int) (dif, dea, macdHist []float64) {
	if len(klines) < 1 {
		return nil, nil, nil
	}

	fastEMA := calcEMA(klines, fastPeriod)
	slowEMA := calcEMA(klines, slowPeriod)
	if fastEMA == nil || slowEMA == nil {
		return nil, nil, nil
	}

	dif = make([]float64, len(klines))
	for i := 0; i < len(klines); i++ {
		dif[i] = fastEMA[i] - slowEMA[i]
	}

	dea = calcEMAFromValues(dif, signalPeriod)
	if dea == nil {
		return nil, nil, nil
	}

	macdHist = make([]float64, len(klines))
	for i := 0; i < len(klines); i++ {
		macdHist[i] = (dif[i] - dea[i]) * 2
	}

	return dif, dea, macdHist
}

// ---------------------------------------------------------------------------
// 策略评估函数
// ---------------------------------------------------------------------------

// evaluateByStrategy 根据策略名称调用对应的评估函数
func evaluateByStrategy(name string, klines []market_data.KLine) (float64, string) {
	switch name {
	case "momentum":
		return evaluateMomentum(klines)
	case "breakout":
		return evaluateBreakout(klines)
	case "reversal":
		return evaluateReversal(klines)
	case "shadow_line":
		return evaluateShadowLine(klines)
	case "golden_needle":
		return evaluateGoldenNeedle(klines)
	case "macd_divergence":
		return evaluateMACDDivergence(klines)
	case "simple_volume_spike":
		return evaluateVolumeSpike(klines)
	default:
		return 0, ""
	}
}

// evaluateMomentum 评估动量策略
func evaluateMomentum(klines []market_data.KLine) (float64, string) {
	n := len(klines)
	if n < 20 {
		return 0, ""
	}

	consecutiveUp := 0
	cumulativeGainPct := 0.0

	for i := n - 1; i >= 1; i-- {
		prevClose := klines[i-1].Close
		if prevClose <= 0 {
			break
		}
		if klines[i].Close > prevClose {
			consecutiveUp++
			changePct := (klines[i].Close - prevClose) / prevClose * 100
			cumulativeGainPct += changePct
		} else {
			break
		}
	}

	if consecutiveUp < 3 {
		return 0, ""
	}

	ma20 := calcSMA(klines, 20)
	if ma20 == nil {
		return 0, ""
	}

	ma20Now := ma20[n-1]
	ma20Before := ma20[n-6]
	if ma20Before <= 0 {
		for j := n - 6; j >= 20; j-- {
			if ma20[j] > 0 {
				ma20Before = ma20[j]
				break
			}
		}
	}

	slopeUp := ma20Now > ma20Before

	avgVol5 := avgVolume(klines, 5)
	lastVol := float64(klines[n-1].Volume)
	volumeRatio := 1.0
	if avgVol5 > 0 {
		volumeRatio = lastVol / avgVol5
	}
	volumeConfirmed := lastVol > avgVol5

	rawScore := cumulativeGainPct*0.4 + float64(consecutiveUp)*0.3 + volumeRatio*0.3
	score := rawScore / 100.0

	if !slopeUp || !volumeConfirmed {
		score *= 0.6
	}

	if score > 1.0 {
		score = 1.0
	}
	if score < 0 {
		score = 0
	}

	slope := "向下"
	if slopeUp {
		slope = "向上"
	}
	detail := fmt.Sprintf("连续%d日上涨，累计涨幅%.2f%%，20日均线斜率%s，量比%.2f",
		consecutiveUp, cumulativeGainPct, slope, volumeRatio)

	return score, detail
}

// evaluateBreakout 评估突破策略
func evaluateBreakout(klines []market_data.KLine) (float64, string) {
	n := len(klines)
	if n < 60 {
		return 0, ""
	}

	ma20 := calcSMA(klines, 20)
	ma60 := calcSMA(klines, 60)
	if ma20 == nil || ma60 == nil {
		return 0, ""
	}

	lastClose := klines[n-1].Close
	ma20Val := ma20[n-1]
	ma60Val := ma60[n-1]

	if ma20Val <= 0 || ma60Val <= 0 {
		return 0, ""
	}

	breakoutAmplitude := (lastClose - ma20Val) / ma20Val
	if breakoutAmplitude <= 0.02 {
		return 0, ""
	}

	consolidationDays := 0
	for i := n - 2; i >= 0; i-- {
		if klines[i].Close < ma20[i] {
			consolidationDays++
		} else {
			break
		}
	}
	if consolidationDays < 3 {
		return 0, ""
	}

	avgVol5 := avgVolume(klines, 5)
	lastVol := float64(klines[n-1].Volume)
	volumeRatio := 1.0
	if avgVol5 > 0 {
		volumeRatio = lastVol / avgVol5
	}
	if volumeRatio < 1.2 {
		return 0, ""
	}

	ma60Breakout := lastClose > ma60Val
	ma60Bonus := 0.0
	ma60Detail := ""
	if ma60Breakout {
		ma60Bonus = 0.2
		ma60Detail = "，同时突破60日均线"
	}

	score := breakoutAmplitude*0.5 + volumeRatio*0.3 + ma60Bonus
	if score > 1.0 {
		score = 1.0
	}
	if score < 0 {
		score = 0
	}

	detail := fmt.Sprintf("突破20日均线，突破幅度%.2f%%，盘整%d日后放量突破，量比%.2f%s",
		breakoutAmplitude*100, consolidationDays, volumeRatio, ma60Detail)

	return score, detail
}

// evaluateReversal 评估反转策略
func evaluateReversal(klines []market_data.KLine) (float64, string) {
	n := len(klines)
	if n < 15 {
		return 0, ""
	}

	rsi := calcRSI(klines, 14)
	if rsi == nil {
		return 0, ""
	}

	lastRSI := rsi[n-1]
	if lastRSI >= 30 {
		return 0, ""
	}

	downDays := 0
	for i := n - 1; i >= 1; i-- {
		if klines[i].Close < klines[i-1].Close {
			downDays++
		} else {
			break
		}
	}
	if downDays < 3 {
		return 0, ""
	}

	last := klines[n-1]
	isBullish := last.Close > last.Open
	if !isBullish {
		return 0, ""
	}

	bullishGainPct := 0.0
	if last.Open > 0 {
		bullishGainPct = (last.Close - last.Open) / last.Open * 100
	}

	rsiScore := (30 - lastRSI) / 30.0
	downDaysScore := float64(downDays) / 10.0
	bullishScore := bullishGainPct * 0.2

	score := rsiScore*0.5 + downDaysScore*0.3 + bullishScore
	if score < 0 {
		score = 0
	}
	if score > 1.0 {
		score = 1.0
	}

	detail := fmt.Sprintf("RSI=%.1f(超卖)，连续下跌%d日，收阳线涨幅%.2f%%",
		lastRSI, downDays, bullishGainPct)

	return score, detail
}

// evaluateShadowLine 评估长下影线策略
func evaluateShadowLine(klines []market_data.KLine) (float64, string) {
	n := len(klines)
	if n < 2 {
		return 0, ""
	}

	last := klines[n-1]
	klineHeight := last.High - last.Low
	if klineHeight < 0.0001 {
		return 0, ""
	}

	body := math.Abs(last.Close - last.Open)
	bodyBottom := math.Min(last.Open, last.Close)
	bodyTop := math.Max(last.Open, last.Close)
	lowerShadow := bodyBottom - last.Low
	upperShadow := last.High - bodyTop

	shadowRatio := lowerShadow / klineHeight
	upperShadowRatio := upperShadow / klineHeight
	bodyRatio := body / klineHeight

	if shadowRatio < 0.5 || upperShadowRatio > 0.3 || bodyRatio > 0.5 {
		return 0, ""
	}

	detail := fmt.Sprintf("长下影线形态，下影线占比%.2f，上影线占比%.2f，实体占比%.2f",
		shadowRatio, upperShadowRatio, bodyRatio)

	return shadowRatio, detail
}

// evaluateGoldenNeedle 评估金针探底策略
func evaluateGoldenNeedle(klines []market_data.KLine) (float64, string) {
	n := len(klines)
	if n < 10 {
		return 0, ""
	}

	last := klines[n-1]
	body := math.Abs(last.Close - last.Open)
	if body < 0.0001 {
		return 0, ""
	}

	klineHeight := last.High - last.Low
	if klineHeight < 0.0001 {
		return 0, ""
	}

	bodyBottom := math.Min(last.Open, last.Close)
	shadowToBody := (bodyBottom - last.Low) / body
	bodyRatio := body / klineHeight
	// 默认参数：minShadowToBodyRatio=0.8, maxBodyRatio=0.2
	if shadowToBody < 0.8 || bodyRatio > 0.2 {
		return 0, ""
	}

	// 近期新低检查（默认lookback=9）
	lookback := 9
	if n < lookback+1 {
		return 0, ""
	}
	currentLow := last.Low
	minLow := klines[n-lookback].Low
	for i := n - lookback + 1; i < n; i++ {
		if klines[i].Low < minLow {
			minLow = klines[i].Low
		}
	}
	if currentLow > minLow {
		return 0, ""
	}

	// 放量检查（默认volumeRatio=1.5, volumeMaDays=5）
	volumeMaDays := 5
	if n < volumeMaDays+1 {
		return 0, ""
	}
	var sum int64 = 0
	for i := n - volumeMaDays; i < n; i++ {
		sum += klines[i].Volume
	}
	avgVol := float64(sum) / float64(volumeMaDays)
	volRatio := float64(last.Volume) / avgVol
	if volRatio < 1.5 {
		return 0, ""
	}

	detail := fmt.Sprintf("金针探底，下影线/实体=%.2f，实体占比%.2f，量比%.2f",
		shadowToBody, bodyRatio, volRatio)

	return shadowToBody, detail
}

// evaluateMACDDivergence 评估MACD底背离策略
func evaluateMACDDivergence(klines []market_data.KLine) (float64, string) {
	n := len(klines)
	if n < 40 {
		return 0, ""
	}

	fastPeriod := 12
	slowPeriod := 26
	signalPeriod := 9
	lookbackDays := 10
	minDivergenceStrength := 0.01

	dif, dea, _ := calcMACD(klines, fastPeriod, slowPeriod, signalPeriod)
	if dif == nil || dea == nil {
		return 0, ""
	}

	index := n - 1
	if index < lookbackDays {
		return 0, ""
	}

	pastIdx := index - lookbackDays

	currentLow := klines[index].Low
	pastLow := klines[pastIdx].Low
	currentDIF := dif[index]
	pastDIF := dif[pastIdx]

	priceLower := currentLow < pastLow
	difHigher := currentDIF > pastDIF
	difBelowZero := currentDIF < 0

	if !priceLower || !difHigher || !difBelowZero {
		return 0, ""
	}

	absPastDIF := math.Abs(pastDIF)
	if absPastDIF < 0.0001 {
		return 0, ""
	}
	divergenceStrength := (currentDIF - pastDIF) / absPastDIF
	if divergenceStrength < minDivergenceStrength {
		return 0, ""
	}

	priceChangeRatio := (currentLow - pastLow) / pastLow * 100

	detail := fmt.Sprintf("MACD底背离 前低=%.2f 现低=%.2f(%.2f%%) 强度=%.4f",
		pastLow, currentLow, priceChangeRatio, divergenceStrength)

	return divergenceStrength, detail
}

// evaluateVolumeSpike 评估放量检测策略
func evaluateVolumeSpike(klines []market_data.KLine) (float64, string) {
	n := len(klines)
	if n < 2 {
		return 0, ""
	}

	last := klines[n-1]
	prev := klines[n-2]

	klineHeight := last.High - last.Low
	if klineHeight < 0.0001 || prev.Volume <= 0 {
		return 0, ""
	}

	body := math.Abs(last.Close - last.Open)
	bodyRatio := body / klineHeight

	currentVol := float64(last.Volume)
	prevVol := float64(prev.Volume)
	volChangeRatio := currentVol / prevVol

	// 默认volumeRatio=1.2
	if volChangeRatio < bodyRatio*1.2 {
		return 0, ""
	}

	spikeRatio := currentVol / (prevVol * bodyRatio)

	detail := fmt.Sprintf("放量检测，量比%.2f，实体占比%.2f，成交额比%.2f",
		spikeRatio, bodyRatio, volChangeRatio)

	return spikeRatio, detail
}

// ---------------------------------------------------------------------------
// 统计函数
// ---------------------------------------------------------------------------

// calcMaxDrawdown 根据信号计算最大回撤
func calcMaxDrawdown(signals []*entity.BacktestSignal) float64 {
	if len(signals) == 0 {
		return 0
	}

	cumulative := make([]float64, len(signals)+1)
	cumulative[0] = 1.0
	for i, sig := range signals {
		cumulative[i+1] = cumulative[i] * (1 + sig.ReturnPct/100)
	}

	maxDrawdown := 0.0
	peak := cumulative[0]

	for _, v := range cumulative[1:] {
		if v > peak {
			peak = v
		}
		dd := (peak - v) / peak
		if dd > maxDrawdown {
			maxDrawdown = dd
		}
	}

	return roundTo(maxDrawdown*100, 2)
}
