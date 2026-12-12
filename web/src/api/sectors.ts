import client from './client'
import type { Sector, PaginatedResponse } from '../types'

export async function fetchSectors(): Promise<Sector[]> {
  const res: PaginatedResponse<Sector> = await client.get('/sectors')
  return res.items
}

export async function fetchSector(id: number): Promise<Sector> {
  return client.get(`/sectors/${id}`)
}

export async function createSector(data: Partial<Sector>): Promise<{ id: number }> {
  return client.post('/sectors', data)
}

export async function updateSector(id: number, data: Partial<Sector>): Promise<void> {
  return client.put(`/sectors/${id}`, data)
}

export async function deleteSector(id: number): Promise<void> {
  return client.delete(`/sectors/${id}`)
}

export async function updateAllSectors(): Promise<{ success: boolean; message: string; count: number }> {
  return client.put('/sectors/update')
}
