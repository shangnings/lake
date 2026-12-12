import client from './client'
import type { WatchlistItem, PaginatedResponse } from '../types'

export async function fetchWatchlist(): Promise<WatchlistItem[]> {
  const res: PaginatedResponse<WatchlistItem> = await client.get('/watchlist')
  return res.items
}

export async function addWatchlist(data: {
  stock_code: string
  full_code?: string
  stock_name?: string
  sector_name?: string
}): Promise<void> {
  return client.post('/watchlist', data)
}

export async function removeWatchlist(id: number): Promise<void> {
  return client.delete(`/watchlist/${id}`)
}

export async function clearWatchlist(): Promise<void> {
  return client.delete('/watchlist')
}
