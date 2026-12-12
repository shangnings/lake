export interface Sector {
  id: number
  name: string
  code: string
  type: string
  status: string
  description?: string
  parent_id?: number
  sort_order?: number
  created_at: string
}

export interface Stock {
  id: number
  code: string
  full_code?: string
  name: string
  name_en?: string
  region?: string
  instrument_type?: string
  sector_id?: number
  listing_date?: string
  status: string
  market?: string
  industry?: string
  float_shares?: number
  total_shares?: number
  tick_size?: number
  description?: string
  created_at: string
}

export interface Task {
  id: number
  name: string
  description?: string
  strategy_id: string
  strategy_name?: string
  sector_id?: number
  period_type: string
  period_value?: number
  cron_expr?: string
  at_hour?: number
  at_minute?: number
  kline_level?: string
  stock_scope?: string
  exchange_filter?: string
  target_stocks?: string
  strategy_config?: string
  min_score?: number
  top_n?: number
  status: string
  is_enabled: boolean
  duration_seconds?: number
  result_count?: number
  last_executed_at?: string
  next_executed_at?: string
  error_message?: string
  executor_type?: string  // "go" | "python"
  sim_account_id?: number | null
  created_at: string
}

export interface Position {
  id: number
  stock_code: string
  stock_name: string
  shares: number
  cost_price: number
  buy_date?: string
  stop_percent: number
  stop_price: number
  status: string         // holding / stopped / closed
  triggered_price?: number
  triggered_at?: string
  close_price?: number
  closed_at?: string
  profit?: number
  memo?: string
  created_at: string
  updated_at?: string
}

export interface TaskResult {
  id?: number
  task_id?: number
  stock_code: string
  full_code: string
  stock_name: string
  strategy_name?: string
  calculation_result: string
  period_match?: string
  score: number
  match_time: string
}

export interface TaskDetail {
  task: Task
  execution?: {
    start_time?: string
    end_time?: string
    duration_sec: number
    result_count: number
    error_message?: string
  }
  results: TaskResult[]
  total_results: number
}

export interface Provider {
  id: number
  name: string
  label: string
  is_active: boolean
  config: string
  created_at: string
}

// 前端展示用的 Provider 配置表单字段
export const PROVIDER_NAMES: Record<string, string> = {
  tickflow: 'TickFlow',
  snowball: '雪球',
  sina: '新浪财经',
  akshare: 'AKShare',
}

export interface Strategy {
  id: number
  code: string
  name: string
  version: string
  description?: string
  config_json?: string
  formula?: string
  is_active: boolean
  created_at: string
}

export interface PaginatedResponse<T> {
  total: number
  items: T[]
}

export type Platform = 'tonghuashun' | 'eastmoney' | 'xueqiu'

export interface WatchlistItem {
  id: number
  stock_code: string
  full_code: string
  stock_name: string
  sector_name: string
  added_at: string
}

export interface SimAccount {
  id: number
  name: string
  initial_balance: number
  cash: number
  strategy_id?: string
  stock_scope?: string
  sector_id?: number | null
  target_stocks?: string
  exchange_filter?: string
  kline_level?: string
  trade_amount?: number
  top_n?: number
  min_score?: number
  max_positions?: number
  max_per_position_pct?: number
  diversify_sectors?: boolean
  stop_percent?: number
  take_profit_percent?: number
  smart_pricing?: boolean
  slippage_pct?: number
  order_timeout_min?: number
  status?: string
  created_at: string
  updated_at: string
}

export interface SimAccountDetail {
  account: SimAccount
  total_asset: number
  position_value: number
  total_profit: number
  win_rate: number
  total_trades: number
  avg_return: number
  holdings: SimHoldingItem[]
  recent_trades: SimTrade[]
  task?: any
}

export interface SimHoldingItem {
  stock_code: string
  stock_name?: string
  shares: number
  cost_price: number
  current_price: number
  market_value: number
  profit_pct: number
}

export interface SimOrder {
  id: number
  account_id: number
  stock_code: string
  stock_name: string
  direction: string
  order_type: string
  price: number
  quantity: number
  filled_qty: number
  avg_price: number
  status: string
  strategy_name?: string
  execution_type?: string
  memo?: string
  created_at: string
  updated_at: string
}

export interface SimTrade {
  id: number
  account_id: number
  order_id: number
  stock_code: string
  stock_name: string
  direction: string
  price: number
  quantity: number
  amount: number
  trade_time: string
  created_at: string
}

export interface TradeAccount {
  id: number
  name: string
  initial_balance: number
  cash: number
  strategy_id?: string
  stock_scope?: string
  sector_id?: number | null
  target_stocks?: string
  exchange_filter?: string
  kline_level?: string
  trade_amount?: number
  status?: string
  top_n?: number
  min_score?: number
  max_positions?: number
  max_per_position_pct?: number
  diversify_sectors?: boolean
  stop_percent?: number
  take_profit_percent?: number
  smart_pricing?: boolean
  slippage_pct?: number
  order_timeout_min?: number
  created_at: string
  updated_at?: string
}

export interface TradeOrder {
  id: number
  account_id: number
  stock_code: string
  stock_name: string
  direction: string
  order_type: string
  price: number
  quantity: number
  filled_qty: number
  avg_price: number
  status: string
  created_at: string
}

export interface TradeTrade {
  id: number
  account_id: number
  order_id: number
  stock_code: string
  stock_name: string
  direction: string
  price: number
  quantity: number
  amount: number
  trade_time: string
}

export interface TradeAccountDetail {
  account: TradeAccount
  total_asset: number
  position_value: number
  total_profit: number
  win_rate: number
  total_trades: number
  holdings: { stock_code: string; shares: number; cost_price: number; current_price: number; market_value: number; profit_pct: number }[]
  recent_trades: TradeTrade[]
  task?: any
}

export interface Alert {
  id: number
  type: string
  level: string
  title: string
  message: string
  source: string
  is_read: boolean
  read_at?: string
  created_at: string
}

export interface CalendarEvent {
  start_date: string
  end_date: string
  event_code: string
  event_name: string
  event_type: string
  content: string
  sponsor_name: string
  city: string
  event_days: string[]
}

export interface CalendarEventsByDate {
  date: string
  events: CalendarEvent[]
}

export interface PerformanceReport {
  total_trades: number
  won_trades: number
  lost_trades: number
  win_rate: number
  total_profit: number
  avg_profit: number
  avg_win: number
  avg_loss: number
  max_drawdown: number
  profit_factor: number
  sharpe_ratio: number
  sortino_ratio: number
  calmar_ratio: number
  profit_curve: { date: string; profit: number; cumulative: number }[]
  monthly_stats: { month: string; trades: number; wins: number; profit: number; win_rate: number }[]
}

// 缠论 K 线数据
export interface KLineItem {
  date: string
  date_ms: number
  open: number
  high: number
  low: number
  close: number
  volume: number
  turnover?: number
}

// 笔
export interface BiItem {
  idx: number
  start_idx: number
  end_idx: number
  start_price: number
  end_price: number
  dir: 'up' | 'down'
  is_sure: boolean
}

// 中枢
export interface ZhongshuItem {
  idx: number
  high: number
  low: number
  start_idx: number
  end_idx: number
  bi_count: number
}

// 买卖点
export interface BSPItem {
  idx: number
  type: string
  is_buy: boolean
  price: number
  date: string
  is_sure: boolean
}

// 缠论分析查询参数
export interface ChanAnalysisParams {
  days?: number
  adjust?: string
}

// 缠论分析
export interface ChanAnalysis {
  stock_code: string
  period: string
  klines: KLineItem[]
  bi_list: BiItem[]
  zhongshu_list: ZhongshuItem[]
  bsp_list: BSPItem[]
}

// K 线响应
export interface KLineResponse {
  stock_code: string
  period: string
  klines: KLineItem[]
}
