import client from './client'
import type { Stock, PaginatedResponse } from '../types'

export async function fetchStocksByMarket(market = '', page = 1, size = 20): Promise<PaginatedResponse<Stock>> {
  return client.get('/stocks', { params: { market, page, size } })
}

export async function searchStocks(keyword: string, page = 1, size = 20): Promise<PaginatedResponse<Stock>> {
  return client.get('/stocks/search', { params: { keyword, page, size } })
}

export async function fetchStock(id: number): Promise<Stock> {
  return client.get(`/stocks/${id}`)
}

export async function fetchStockName(code: string): Promise<{ code: string; name: string }> {
  return client.get(`/stocks/${code}/name`)
}

export async function createStock(data: Partial<Stock>): Promise<{ id: number }> {
  return client.post('/stocks', data)
}

export async function updateStock(id: number, data: Partial<Stock>): Promise<void> {
  return client.put(`/stocks/${id}`, data)
}

export async function manualUpdateStock(id: number): Promise<void> {
  return client.post(`/stocks/${id}/update`)
}

export async function updateAllStocks(): Promise<{ success: boolean; message: string; count: number }> {
  return client.put('/stocks/update')
}
