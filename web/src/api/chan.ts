import client from './client'
import type { ChanAnalysis, ChanAnalysisParams } from '../types'

export async function fetchChanAnalysis(
  stockCode: string,
  options?: ChanAnalysisParams,
): Promise<ChanAnalysis> {
  const params = new URLSearchParams()
  if (options?.days) params.set('days', String(options.days))
  if (options?.adjust) params.set('adjust', options.adjust)

  const query = params.toString() ? `?${params.toString()}` : ''
  const res = await client.get(`/chan/${stockCode}${query}`) as unknown as ChanAnalysis
  return res || {}
}

export async function fetchChanAnalysisRaw(
  stockCode: string,
  options?: ChanAnalysisParams,
): Promise<{ data: ChanAnalysis; error?: string }> {
  try {
    const data = await fetchChanAnalysis(stockCode, options)
    return { data }
  } catch (err: unknown) {
    const msg = err instanceof Error ? err.message : '请求失败'
    return { data: {} as ChanAnalysis, error: msg }
  }
}
