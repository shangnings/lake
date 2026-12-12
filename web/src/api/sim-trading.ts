import client from './client'
import type { SimAccount, SimOrder, SimTrade, SimAccountDetail, PerformanceReport } from '../types'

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
  account: SimAccount
  total_asset: number
  position_value: number
  total_profit: number
  trade_count: number
}

// 账户管理
export const createAccount = (data: CreateAccountRequest) =>
  client.post('/sim/accounts', data) as Promise<SimAccount>

export const listAccounts = () =>
  client.get('/sim/accounts') as Promise<{ total: number; items: SimAccount[] }>

export const getAccountSummary = (id: number) =>
  client.get(`/sim/accounts/${id}/summary`) as Promise<AccountSummary>

export const fetchAccountDetail = (id: number) =>
  client.get(`/sim/accounts/${id}/detail`) as Promise<SimAccountDetail>

export const updateAccount = (id: number, data: Partial<CreateAccountRequest>) =>
  client.put(`/sim/accounts/${id}`, data) as Promise<SimAccount>

export const deleteAccount = (id: number) =>
  client.delete(`/sim/accounts/${id}`) as Promise<{ message: string }>

export const toggleAccount = (id: number, enabled: boolean) =>
  client.post(`/sim/accounts/${id}/toggle`, { enabled }) as Promise<{ message: string }>

// 订单管理
export const placeOrder = (data: PlaceOrderRequest) =>
  client.post('/sim/orders', data) as Promise<SimOrder>

export const listOrders = (params?: { status?: string; account_id?: number }) =>
  client.get('/sim/orders', { params }) as Promise<{ total: number; items: SimOrder[] }>

export const getOrder = (id: number) =>
  client.get(`/sim/orders/${id}`) as Promise<SimOrder>

export const cancelOrder = (id: number) =>
  client.post(`/sim/orders/${id}/cancel`) as Promise<{ message: string }>

// 成交记录
export const listTrades = (params?: { account_id?: number }) =>
  client.get('/sim/trades', { params }) as Promise<{ total: number; items: SimTrade[] }>

export const fetchPerformance = (id: number) =>
  client.get(`/sim/accounts/${id}/performance`) as Promise<PerformanceReport>
