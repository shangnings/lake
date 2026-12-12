import client from './client'
import type { Position } from '../types'

export async function fetchPositionList(status?: string): Promise<{ items: Position[]; total: number }> {
  return client.get('/positions', { params: status ? { status } : {} })
}

export async function createPosition(data: Partial<Position>): Promise<{ id: number }> {
  return client.post('/positions', data)
}

export async function updatePosition(id: number, data: Partial<Position>): Promise<void> {
  return client.put(`/positions/${id}`, data)
}

export async function deletePosition(id: number): Promise<void> {
  return client.delete(`/positions/${id}`)
}

export async function closePosition(id: number, data: { close_price: number; closed_at?: string }): Promise<void> {
  return client.post(`/positions/${id}/close`, data)
}

export async function fetchPositionStats(): Promise<{
  total_trades: number
  won_trades: number
  win_rate: number
  total_profit: number
  holding_count: number
}> {
  return client.get('/positions/stats')
}

export interface ProfitTrendPoint {
  date: string
  profit: number
  cumulative_profit: number
}

export async function fetchProfitTrend(): Promise<ProfitTrendPoint[]> {
  return client.get('/positions/profit-trend')
}
