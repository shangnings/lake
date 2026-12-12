import client from './client'
import type { Task, TaskDetail, PaginatedResponse } from '../types'

export async function fetchTasks(page = 1, size = 20): Promise<PaginatedResponse<Task>> {
  return client.get('/tasks', { params: { page, size } })
}

export async function fetchTasksAll(): Promise<Task[]> {
  const res: PaginatedResponse<Task> = await client.get('/tasks', { params: { page: 1, size: 1000 } })
  return res.items
}

export async function fetchTask(id: number): Promise<Task> {
  return client.get(`/tasks/${id}`)
}

export async function createTask(data: Partial<Task>): Promise<{ id: number }> {
  return client.post('/tasks', data)
}

export async function updateTask(id: number, data: Partial<Task>): Promise<void> {
  return client.put(`/tasks/${id}`, data)
}

export async function deleteTask(id: number): Promise<void> {
  return client.delete(`/tasks/${id}`)
}

export async function retryTask(id: number): Promise<void> {
  return client.post(`/tasks/${id}/retry`)
}

export async function toggleTask(id: number): Promise<{ is_enabled: boolean }> {
  return client.post(`/tasks/${id}/toggle`)
}

export async function executeTask(id: number): Promise<void> {
  return client.post(`/tasks/${id}/execute`)
}

export async function fetchTaskResults(id: number, page = 1, size = 20): Promise<TaskDetail> {
  return client.get(`/tasks/${id}/results`, { params: { page, size } })
}
