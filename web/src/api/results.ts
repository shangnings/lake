import client from './client'
import type { TaskResult, PaginatedResponse } from '../types'

export async function fetchResults(page = 1, size = 20): Promise<PaginatedResponse<TaskResult>> {
  return client.get('/results', { params: { page, size } })
}

export async function fetchResult(id: number): Promise<TaskResult> {
  return client.get(`/results/${id}`)
}
