import client from './client'
import type { Provider, PaginatedResponse } from '../types'

export async function fetchProviders(): Promise<Provider[]> {
  const res: PaginatedResponse<Provider> = await client.get('/providers')
  return res.items
}

export async function fetchActiveProvider(): Promise<Provider | null> {
  const res: { provider: Provider | null } = await client.get('/providers/active')
  return res.provider
}

export async function createProvider(data: Partial<Provider>): Promise<{ id: number }> {
  return client.post('/providers', data)
}

export async function updateProvider(id: number, data: Partial<Provider>): Promise<void> {
  return client.put(`/providers/${id}`, data)
}

export async function activateProvider(id: number): Promise<void> {
  return client.post(`/providers/${id}/activate`)
}

export interface TestProviderResult {
  name: string
  success: boolean
  latency_ms?: number
  error?: string
  stock_code: string
  price?: number
}

export async function testProvider(id: number): Promise<TestProviderResult> {
  return client.post(`/providers/${id}/test`)
}

export async function deleteProvider(id: number): Promise<void> {
  return client.delete(`/providers/${id}`)
}
