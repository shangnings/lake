import client from './client'
import type { TradeAccount, TradeOrder, TradeTrade, TradeAccountDetail, PerformanceReport } from '../types'

export interface CreateAccountRequest {
  name: string
  initial_balance: number
  strategy_id?: string
  trade_amount?: number
  exchange_filter?: string
  stock_scope?: string
  target_stocks?: string
  kline_level?: string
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
}

export interface PlaceOrderRequest {
  account_id: number
  stock_code: string
  stock_name: string
  direction: 'buy' | 'sell'
  order_type: 'market' | 'limit' | 'stop'
  price?: number
  quantity: number
  strategy_name?: string
  memo?: string
}

export interface AccountSummary {
  account: TradeAccount
  total_asset: number
  position_value: number
  total_profit: number
  trade_count: number
}

// 账户管理
export const createAccount = (data: CreateAccountRequest) =>
  client.post('/trade/accounts', data) as Promise<TradeAccount>

export const listAccounts = () =>
  client.get('/trade/accounts') as Promise<{ total: number; items: TradeAccount[] }>

export const getAccountSummary = (id: number) =>
  client.get(`/trade/accounts/${id}/summary`) as Promise<AccountSummary>

export const fetchAccountDetail = (id: number) =>
  client.get(`/trade/accounts/${id}/detail`) as Promise<TradeAccountDetail>

export const updateAccount = (id: number, data: Partial<CreateAccountRequest>) =>
  client.put(`/trade/accounts/${id}`, data) as Promise<TradeAccount>

export const deleteAccount = (id: number) =>
  client.delete(`/trade/accounts/${id}`) as Promise<{ message: string }>

export const toggleAccount = (id: number, enabled: boolean) =>
  client.post(`/trade/accounts/${id}/toggle`, { enabled }) as Promise<{ message: string }>

// 订单管理
export const placeOrder = (data: PlaceOrderRequest) =>
  client.post('/trade/orders', data) as Promise<TradeOrder>

export const listOrders = (params?: { status?: string; account_id?: number }) =>
  client.get('/trade/orders', { params }) as Promise<{ total: number; items: TradeOrder[] }>

export const getOrder = (id: number) =>
  client.get(`/trade/orders/${id}`) as Promise<TradeOrder>

export const cancelOrder = (id: number) =>
  client.post(`/trade/orders/${id}/cancel`) as Promise<{ message: string }>

// 成交记录
export const listTrades = (params?: { account_id?: number }) =>
  client.get('/trade/trades', { params }) as Promise<{ total: number; items: TradeTrade[] }>

export const fetchPerformance = (id: number) =>
  client.get(`/trade/accounts/${id}/performance`) as Promise<PerformanceReport>
