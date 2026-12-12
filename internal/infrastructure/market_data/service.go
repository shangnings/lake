package market_data

import (
	"context"
	"time"
)

// KLine K线数据
type KLine struct {
	Time   time.Time
	Open   float64
	High   float64
	Low    float64
	Close  float64
	Volume int64
}

// Quote 实时报价
type Quote struct {
	Code    string
	Name    string
	Current float64
	Percent float64
	High    float64
	Low     float64
	Open    float64
	Volume  int64
	Amount  float64
}

// BatchQuote 批量行情快照结果（按请求顺序返回）
type BatchQuote struct {
	ThsCode   string  // 同花顺 thscode（如 600519.SH）
	Ticker    string  // 纯代码（如 600519）
	Name      string  // 股票名称
	Current   float64 // 最新价
	Percent   float64 // 涨跌幅（%）
	High      float64 // 最高价
	Low       float64 // 最低价
	Open      float64 // 开盘价
	PrevPrice float64 // 前收盘价
	Volume    int64   // 成交量
	Turnover  float64 // 成交额
	Success   bool    // 是否获取成功（失败时 name 为空，其他字段为 0）
}

// ValuationSnapshot 估值快照
type ValuationSnapshot struct {
	ThsCode  string  // 同花顺 thscode
	Ticker   string  // 纯代码
	Name     string  // 股票名称
	PETTM    float64 // 市盈率 TTM
	PEMRQ    float64 // 市盈率 MRQ
	PBMRQ    float64 // 市净率 MRQ
	PSTTM    float64 // 市销率 TTM
	PCFTTM   float64 // 市现率 TTM
	Success  bool    // 是否获取成功
}

// BatchKLine 批量历史K线结果（按请求代码顺序）
type BatchKLine struct {
	ThsCode string
	Timestamp *int64  // 数据就绪时间，nil 表示无数据
	KLines  []KLine // 该标的的K线，空数组表示有记录但无数据
	Success bool    // 是否获取成功
}

// MarketDataService 行情数据服务接口
type MarketDataService interface {
	// GetKLine 获取单只股票K线数据
	// 文档地址: https://fuyao.aicubes.cn/docs/api-reference/prices/ (历史K线)
	GetKLine(ctx context.Context, stockCode string, days int) ([]KLine, error)
	// GetLatestQuote 获取单只股票最新报价
	// 文档地址: https://fuyao.aicubes.cn/docs/api-reference/prices/ (行情快照)
	GetLatestQuote(ctx context.Context, stockCode string) (*Quote, error)
	// GetBatchQuotes 批量获取多只股票行情快照
	// 同花顺文档: GET /api/a-share/prices/snapshot?thscodes=600519.SH,000001.SZ
	// 文档地址: https://fuyao.aicubes.cn/docs/api-reference/prices/ (行情快照 - 批量thscodes参数)
	// 注意: thscodes 逗号分隔，给定时忽略分页参数，单次最多100个代码
	GetBatchQuotes(ctx context.Context, thscodes []string) ([]BatchQuote, error)
	// GetBatchValuations 批量获取股票估值快照（PE/PB/PS/PCF）
	// 同花顺文档: GET /api/a-share/valuations/snapshot?thscodes=600519.SH,000001.SZ
	// 文档地址: https://fuyao.aicubes.cn/docs/api-reference/valuations/
	// 注意: 一次请求默认最多100个代码
	GetBatchValuations(ctx context.Context, thscodes []string) ([]ValuationSnapshot, error)
	// GetBatchKLines 批量获取多只股票的历史K线
	// 同花顺文档: GET /api/a-share/prices/historical-batch
	// 文档地址: https://fuyao.aicubes.cn/docs/api-reference/prices/ (批量历史K线)
	// 注意: 单次最多10个代码，支持 1d/1w/1mo
	GetBatchKLines(ctx context.Context, thscodes []string, interval string, startMs, endMs int64) ([]BatchKLine, error)
}
