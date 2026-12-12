import React, { useEffect, useRef, useState, useCallback } from 'react'
import {
  createChart,
  createSeriesMarkers,
  ColorType,
  CrosshairMode,
  CandlestickSeries,
  LineSeries,
} from 'lightweight-charts'
import type {
  Time,
  CandlestickData,
  LineData,
  IChartApi,
  ISeriesMarkersPluginApi,
  SeriesMarker,
} from 'lightweight-charts'
import { Spin, Tag, Tooltip, Empty } from 'antd'
import { fetchChanAnalysis } from '../api/chan'
import type { ChanAnalysis } from '../types'

interface ChanChartProps {
  stockCode: string
  days?: number
}

const COLORS = {
  up: '#26a69a',
  down: '#ef5350',
  bi: '#e040fb',
  zsTop: 'rgba(255, 165, 0, 0.4)',
  zsBot: 'rgba(255, 165, 0, 0.4)',
  buyDot: '#69f0ae',
  sellDot: '#ff5252',
}

const ChanChart: React.FC<ChanChartProps> = ({ stockCode, days = 250 }) => {
  const chartContainerRef = useRef<HTMLDivElement>(null)
  const chartRef = useRef<IChartApi | null>(null)
  const candlestickSeriesRef = useRef<any>(null)
  const biLineRef = useRef<any>(null)
  const zsTopRef = useRef<any>(null)
  const zsBotRef = useRef<any>(null)
  const markerPluginRef = useRef<ISeriesMarkersPluginApi<Time> | null>(null)
  const markersRef = useRef<SeriesMarker<Time>[]>([])
  const observerRef = useRef<ResizeObserver | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [chanData, setChanData] = useState<ChanAnalysis | null>(null)

  const loadChanData = useCallback(async () => {
    setLoading(true)
    setError(null)
    try {
      const data = await fetchChanAnalysis(stockCode, { days })
      if (!data?.klines?.length && !data?.bi_list?.length) {
        setError('暂无缠论数据，该股票可能没有足够的 K 线记录')
      }
      setChanData(data)
    } catch (err: unknown) {
      const msg = err instanceof Error ? err.message : '加载失败'
      setError(msg)
    } finally {
      setLoading(false)
    }
  }, [stockCode, days])

  useEffect(() => {
    loadChanData()
  }, [loadChanData])

  const destroyChart = useCallback(() => {
    if (chartRef.current) {
      chartRef.current.remove()
      chartRef.current = null
    }
    if (observerRef.current) {
      observerRef.current.disconnect()
      observerRef.current = null
    }
    candlestickSeriesRef.current = null
    biLineRef.current = null
    zsTopRef.current = null
    zsBotRef.current = null
    markerPluginRef.current = null
  }, [])

  const initChart = useCallback((container: HTMLDivElement) => {
    destroyChart()

    const w = container.clientWidth
    const h = container.clientHeight
    if (w <= 0 || h <= 0) return false

    const chart = createChart(container, {
      width: w,
      height: h,
      layout: {
        background: { type: ColorType.Solid, color: '#0f0f1a' },
        textColor: '#d1d5db',
        fontSize: 12,
      },
      grid: {
        vertLines: { color: 'rgba(42, 46, 57, 0.4)' },
        horzLines: { color: 'rgba(42, 46, 57, 0.4)' },
      },
      crosshair: {
        mode: CrosshairMode.Normal,
        vertLine: {
          color: 'rgba(100, 100, 255, 0.4)',
          width: 1,
          style: 2,
          labelBackgroundColor: '#2c3e50',
        },
        horzLine: {
          color: 'rgba(100, 100, 255, 0.4)',
          width: 1,
          style: 2,
          labelBackgroundColor: '#2c3e50',
        },
      },
      rightPriceScale: {
        borderColor: '#1e1e30',
        scaleMargins: { top: 0.1, bottom: 0.1 },
      },
      timeScale: {
        borderColor: '#1e1e30',
        timeVisible: true,
        secondsVisible: false,
        rightOffset: 5,
        barSpacing: 8,
      },
      handleScroll: {
        vertTouchDrag: false,
      },
    })

    chartRef.current = chart

    const cs = chart.addSeries(CandlestickSeries, {
      upColor: COLORS.up,
      downColor: COLORS.down,
      borderUpColor: COLORS.up,
      borderDownColor: COLORS.down,
      wickUpColor: COLORS.up,
      wickDownColor: COLORS.down,
    })
    candlestickSeriesRef.current = cs
    markerPluginRef.current = createSeriesMarkers(cs, [])

    const bl = chart.addSeries(LineSeries, {
      color: COLORS.bi,
      lineWidth: 2,
      lineStyle: 0,
      priceLineVisible: false,
      lastValueVisible: false,
    })
    biLineRef.current = bl

    const zst = chart.addSeries(LineSeries, {
      color: COLORS.zsTop,
      lineWidth: 1,
      lineStyle: 2,
      priceLineVisible: false,
      lastValueVisible: false,
    })
    zsTopRef.current = zst

    const zsb = chart.addSeries(LineSeries, {
      color: COLORS.zsBot,
      lineWidth: 1,
      lineStyle: 2,
      priceLineVisible: false,
      lastValueVisible: false,
    })
    zsBotRef.current = zsb

    const orb = new ResizeObserver((entries) => {
      for (const entry of entries) {
        const { width, height } = entry.contentRect
        if (width > 0 && height > 0 && chartRef.current) {
          chartRef.current.applyOptions({
            width: Math.floor(width),
            height: Math.floor(height),
          })
        }
      }
    })
    orb.observe(container)
    observerRef.current = orb

    return true
  }, [destroyChart])

  useEffect(() => {
    const container = chartContainerRef.current
    if (!container) return

    const tryInit = () => {
      const rect = container.getBoundingClientRect()
      if (rect.width > 50 && rect.height > 50) {
        try {
          return initChart(container)
        } catch (err: unknown) {
          console.error('缠论图表初始化失败:', err)
          setError(err instanceof Error ? err.message : '图表初始化失败')
          return true
        }
      }
      return false
    }

    if (tryInit()) return

    let retries = 0
    const maxRetries = 10
    const scheduleRetry = () => {
      retries++
      if (retries >= maxRetries) return
      requestAnimationFrame(() => {
        if (tryInit()) return
        scheduleRetry()
      })
    }
    requestAnimationFrame(scheduleRetry)
  }, [initChart, stockCode, days])

  // 数据到达后更新 series 内容
  useEffect(() => {
    if (!candlestickSeriesRef.current || !biLineRef.current || !zsTopRef.current || !zsBotRef.current) return
    if (!chanData) return

    try {
      const { klines, bi_list, zhongshu_list, bsp_list } = chanData

      const klineTimestamps = klines.map((k) => Math.floor(k.date_ms / 1000))
      const klineDates = klines.map((k) => k.date)

      const candleData: CandlestickData[] = klines.map((k) => ({
        time: Math.floor(k.date_ms / 1000) as Time,
        open: k.open,
        high: k.high,
        low: k.low,
        close: k.close,
      }))
      candlestickSeriesRef.current.setData(candleData)

      // 笔数据 — 按 idx 排序，处理相邻重复时间戳
      if (bi_list && bi_list.length > 0) {
        const sorted = [...bi_list].sort((a, b) => a.idx - b.idx)
        const biLineData: LineData[] = []
        let lastTime: number | null = null

        for (const bi of sorted) {
          if (bi.start_idx < 0 || bi.start_idx >= klines.length) continue
          if (bi.end_idx < 0 || bi.end_idx >= klines.length) continue

          const startK = klines[bi.start_idx]
          const endK = klines[bi.end_idx]
          const startTs: number = Math.floor(startK.date_ms / 1000)
          const endTs: number = Math.floor(endK.date_ms / 1000)

          const sTs: number = lastTime !== null && startTs <= lastTime
            ? lastTime + 1
            : startTs

          biLineData.push({
            time: sTs as Time,
            value: startK.close,
          })

          const eTs: number = endTs <= sTs ? sTs + 1 : endTs
          biLineData.push({
            time: eTs as Time,
            value: endK.close,
          })

          lastTime = eTs
        }

        biLineRef.current.setData(biLineData)
      }

      // 中枢上下沿。重叠中枢可能共享日期，按时间唯一化以满足图表库约束。
      if (zhongshu_list && zhongshu_list.length > 0) {
        const zsTopByTime = new Map<number, number>()
        const zsBotByTime = new Map<number, number>()
        for (const zs of zhongshu_list) {
          const sIdx = Math.max(0, zs.start_idx)
          const eIdx = Math.min(zs.end_idx, klines.length - 1)
          if (sIdx > eIdx) continue
          zsTopByTime.set(klineTimestamps[sIdx], zs.high)
          zsTopByTime.set(klineTimestamps[eIdx], zs.high)
          zsBotByTime.set(klineTimestamps[sIdx], zs.low)
          zsBotByTime.set(klineTimestamps[eIdx], zs.low)
        }
        const toLineData = (values: Map<number, number>): LineData[] =>
          Array.from(values.entries())
            .sort(([timeA], [timeB]) => timeA - timeB)
            .map(([time, value]) => ({ time: time as Time, value }))
        zsTopRef.current.setData(toLineData(zsTopByTime))
        zsBotRef.current.setData(toLineData(zsBotByTime))
      } else {
        zsTopRef.current.setData([])
        zsBotRef.current.setData([])
      }

      // 买卖点 markers
      markersRef.current = []
      if (bsp_list) {
        for (const bsp of bsp_list) {
          const bspDateStr = typeof bsp.date === 'string' ? bsp.date.replace(/-/g, '').replace(/\//g, '') : String(bsp.date)
          const matchIdx = klineDates.findIndex(
            (kd) => String(kd).replace(/-/g, '').replace(/\//g, '').slice(0, 8) === bspDateStr.slice(0, 8)
          )
          if (matchIdx >= 0) {
            const k = klines[matchIdx]
            const time = Math.floor(k.date_ms / 1000) as Time
            markersRef.current.push({
              time,
              position: bsp.is_buy ? 'belowBar' : 'aboveBar',
              color: bsp.is_buy ? COLORS.buyDot : COLORS.sellDot,
              shape: bsp.is_buy ? 'arrowUp' : 'arrowDown',
              text: `${bsp.is_buy ? '买' : '卖'}${bsp.type}`,
              size: 2,
            })
          }
        }
      }
      markerPluginRef.current?.setMarkers(markersRef.current)
      chartRef.current?.timeScale().fitContent()
    } catch (err: unknown) {
      console.error('缠论图表渲染失败:', err)
      setError(err instanceof Error ? err.message : '图表渲染失败')
    }
  }, [chanData])

  return (
    <div
      style={{
        height: 500,
        width: '100%',
        display: 'flex',
        flexDirection: 'column',
        position: 'relative',
        backgroundColor: '#0f0f1a',
        border: '1px solid #2c3e50',
        borderRadius: 8,
        overflow: 'hidden',
      }}
    >
      {chanData && (
        <div
          style={{
            display: 'flex',
            gap: 8,
            padding: '6px 12px',
            background: '#1a1a2e',
            flexShrink: 0,
            flexWrap: 'wrap',
            borderBottom: '1px solid rgba(255,255,255,0.06)',
          }}
        >
          <Tag color="blue" style={{ fontSize: 11, padding: '0 6px', height: 20, lineHeight: '20px' }}>
            笔: {chanData.bi_list?.length || 0} 条
          </Tag>
          <Tag color="orange" style={{ fontSize: 11, padding: '0 6px', height: 20, lineHeight: '20px' }}>
            中枢: {chanData.zhongshu_list?.length || 0} 个
          </Tag>
          {chanData.bsp_list?.length ? (
            chanData.bsp_list.map((bsp) => (
              <Tooltip key={bsp.idx} title={`${bsp.is_buy ? '买入' : '卖出'}点 ${bsp.type}`}>
                <Tag color={bsp.is_buy ? 'green' : 'red'} style={{ fontSize: 11, padding: '0 6px', height: 20, lineHeight: '20px' }}>
                  {bsp.is_buy ? '买' : '卖'} {bsp.type} @{bsp.price}
                </Tag>
              </Tooltip>
            ))
          ) : (
            <Tag style={{ fontSize: 11, padding: '0 6px', height: 20, lineHeight: '20px' }}>暂无买卖点</Tag>
          )}
          {chanData.klines?.length > 0 && (
            <Tag color="cyan" style={{ fontSize: 11, padding: '0 6px', height: 20, lineHeight: '20px' }}>
              K线: {chanData.klines.length} 根
            </Tag>
          )}
        </div>
      )}

      {chanData && (
        <div
          style={{
            display: 'flex',
            gap: 16,
            padding: '4px 12px',
            fontSize: 11,
            color: '#888',
            background: '#0f0f1a',
            flexShrink: 0,
            borderBottom: '1px solid rgba(255,255,255,0.04)',
          }}
        >
          <span><span style={{ color: COLORS.bi }}>—</span> 笔</span>
          <span><span style={{ color: COLORS.zsTop }}>──</span> 中枢</span>
          <span><span style={{ color: COLORS.buyDot }}>▲</span> 买点</span>
          <span><span style={{ color: COLORS.sellDot }}>▼</span> 卖点</span>
        </div>
      )}

      <div ref={chartContainerRef} style={{ flex: 1, width: '100%' }} />

      {loading && (
        <Spin style={{ position: 'absolute', top: '50%', left: '50%', transform: 'translate(-50%, -50%)', zIndex: 10 }} />
      )}
      {error && !loading && (
        <div style={{ padding: 40, textAlign: 'center', background: '#0f0f1a' }}>
          <Empty description={error} image={Empty.PRESENTED_IMAGE_SIMPLE} />
        </div>
      )}
    </div>
  )
}

export default ChanChart
