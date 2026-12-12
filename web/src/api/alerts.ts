import client from './client'
import type { Alert, PaginatedResponse } from '../types'

export async function fetchAlerts(unreadOnly = false, limit = 100): Promise<Alert[]> {
  const params: Record<string, string> = { limit: String(limit) }
  if (unreadOnly) params.unread_only = 'true'
  const res: PaginatedResponse<Alert> = await client.get('/alerts', { params })
  return res.items
}

export async function fetchUnreadCount(): Promise<number> {
  const res: { count: number } = await client.get('/alerts/unread-count')
  return res.count
}

export async function markAlertRead(id: number): Promise<void> {
  return client.post(`/alerts/${id}/read`)
}

export async function markAllAlertsRead(): Promise<void> {
  return client.post('/alerts/read-all')
}

export async function deleteAlert(id: number): Promise<void> {
  return client.delete(`/alerts/${id}`)
}
