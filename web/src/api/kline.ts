import client from './client'
import type { ChanAnalysis, KLineItem } from '../types'

export async function fetchKLine(
  stockCode: string,
  options?: { days?: number; adjust?: string; period?: string }
): Promise<KLineItem[]> {
  const params = new URLSearchParams()
  if (options?.days) params.set('days', String(options.days))
  if (options?.adjust) params.set('adjust', options.adjust)
  if (options?.period) params.set('period', options.period)

  const query = params.toString() ? `?${params.toString()}` : ''
  const res = await client.get(`/kline/${stockCode}${query}`) as unknown as { klines?: KLineItem[] }
  return res?.klines || []
}

export async function fetchChanAnalysis(
  stockCode: string,
  options?: { days?: number; adjust?: string }
): Promise<ChanAnalysis> {
  const params = new URLSearchParams()
  if (options?.days) params.set('days', String(options.days))
  if (options?.adjust) params.set('adjust', options.adjust)

  const query = params.toString() ? `?${params.toString()}` : ''
  // axios 拦截器返回 res.data，即后端直接返回的 ChanAnalysis 对象
  const res = await client.get(`/chan/${stockCode}${query}`) as unknown as ChanAnalysis
  return res || {}
}
