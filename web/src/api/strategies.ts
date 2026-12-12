import client from './client'
import type { Strategy, PaginatedResponse } from '../types'

export async function fetchStrategies(): Promise<Strategy[]> {
  const res: PaginatedResponse<Strategy> = await client.get('/strategies')
  return res.items
}

export async function registerStrategy(data: Partial<Strategy>): Promise<{ id: number }> {
  return client.post('/strategies', data)
}

export async function updateStrategy(id: number, data: Partial<Strategy>): Promise<void> {
  return client.put(`/strategies/${id}`, data)
}
