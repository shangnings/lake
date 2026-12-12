import React, { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { Button, Empty, Select, Spin, Switch, Tooltip } from 'antd'
import {
  ReloadOutlined,
  ZoomInOutlined,
  ZoomOutOutlined,
} from '@ant-design/icons'
import { useQuery } from '@tanstack/react-query'
import {
  CandlestickSeries,
  ColorType,
  CrosshairMode,
  HistogramSeries,
  LineSeries,
  createChart,
  createSeriesMarkers,
} from 'lightweight-charts'
import type {
  CandlestickData,
  HistogramData,
  IChartApi,
  IPrimitivePaneRenderer,
  IPrimitivePaneView,
  ISeriesApi,
  ISeriesMarkersPluginApi,
  ISeriesPrimitive,
  LineData,
  MouseEventParams,
  SeriesAttachedParameter,
  SeriesMarker,
  Time,
} from 'lightweight-charts'
import { fetchChanAnalysis } from '../api/chan'
import { fetchKLine } from '../api/kline'
import { fetchStockName } from '../api/stocks'
import { useThemeMode } from '../theme/ThemeContext'
import type { ChanAnalysis, KLineItem } from '../types'

export type QuotePeriod =
  | '1min'
  | '5min'
  | '15min'
  | '30min'
  | '60min'
  | 'day'
  | 'week'
  | 'month'
  | 'quarter'
  | 'year'

interface StockQuoteChartProps {
  stockCode: string
  stockName?: string
  days?: number
  height?: number | string
  defaultPeriod?: QuotePeriod
  defaultAdjust?: string
  initialZoomFactor?: number
  onAdjustChange?: (adjust: string) => void
  chanData?: ChanAnalysis
}

interface QuoteBar extends KLineItem {
  periodKey: string
}

interface MovingAverageLine {
  period: number
  color: string
}

interface ZhongshuBox {
  startTime: Time
  endTime: Time
  high: number
  low: number
  label: string
}

const PERIODS: Array<{ value: QuotePeriod; label: string }> = [
  { value: '1min', label: '1分' },
  { value: '5min', label: '5分' },
  { value: '15min', label: '15分' },
  { value: '30min', label: '30分' },
  { value: '60min', label: '60分' },
  { value: 'day', label: '日K' },
  { value: 'week', label: '周K' },
  { value: 'month', label: '月K' },
  { value: 'quarter', label: '季K' },
  { value: 'year', label: '年K' },
]

const ADJUST_OPTIONS = [
  { value: 'forward', label: '前复权' },
  { value: 'none', label: '不复权' },
  { value: 'backward', label: '后复权' },
]

const MOVING_AVERAGES: MovingAverageLine[] = [
  { period: 5, color: '#f2cc60' },
  { period: 10, color: '#58a6ff' },
  { period: 20, color: '#db61a2' },
  { period: 60, color: '#a371f7' },
]

interface QuoteChartColors {
  background: string
  toolbar: string
  border: string
  text: string
  muted: string
  grid: string
  up: string
  down: string
  volumeUp: string
  volumeDown: string
  macdDif: string
  macdDea: string
  macdUp: string
  macdDown: string
  chanBi: string
  chanZhongshu: string
  chanZhongshuFill: string
  chanZhongshuText: string
  chanBuy: string
  chanSell: string
  shellBackground: string
  headerBackground: string
  toolbarBackground: string
  overlay: string
  overlayStrong: string
}

const DARK_COLORS: QuoteChartColors = {
  background: '#0d1117',
  toolbar: '#161b22',
  border: '#30363d',
  text: '#e6edf3',
  muted: '#8b949e',
  grid: 'rgba(110, 118, 129, 0.18)',
  up: '#f85149',
  down: '#3fb950',
  volumeUp: 'rgba(248, 81, 73, 0.46)',
  volumeDown: 'rgba(63, 185, 80, 0.46)',
  macdDif: '#f2cc60',
  macdDea: '#58a6ff',
  macdUp: 'rgba(248, 81, 73, 0.74)',
  macdDown: 'rgba(63, 185, 80, 0.74)',
  chanBi: '#ff9f0a',
  chanZhongshu: 'rgba(255, 159, 10, 0.72)',
  chanZhongshuFill: 'rgba(255, 159, 10, 0.30)',
  chanZhongshuText: '#ffd28a',
  chanBuy: '#f85149',
  chanSell: '#3fb950',
  shellBackground: 'linear-gradient(180deg, #171e28 0%, #10161f 100%)',
  headerBackground: 'linear-gradient(180deg, #18202b 0%, #121821 100%)',
  toolbarBackground: '#111821',
  overlay: 'rgba(13, 17, 23, 0.82)',
  overlayStrong: 'rgba(13, 17, 23, 0.9)',
}

const LIGHT_COLORS: QuoteChartColors = {
  background: '#ffffff',
  toolbar: '#f8fafc',
  border: '#dbe4ef',
  text: '#172033',
  muted: '#64748b',
  grid: 'rgba(100, 116, 139, 0.14)',
  up: '#d9363e',
  down: '#149c68',
  volumeUp: 'rgba(217, 54, 62, 0.34)',
  volumeDown: 'rgba(20, 156, 104, 0.34)',
  macdDif: '#b77900',
  macdDea: '#2f6fed',
  macdUp: 'rgba(217, 54, 62, 0.6)',
  macdDown: 'rgba(20, 156, 104, 0.6)',
  chanBi: '#e38200',
  chanZhongshu: 'rgba(225, 133, 0, 0.8)',
  chanZhongshuFill: 'rgba(225, 133, 0, 0.20)',
  chanZhongshuText: '#9a5800',
  chanBuy: '#d9363e',
  chanSell: '#149c68',
  shellBackground: 'linear-gradient(180deg, #ffffff 0%, #f7f9fc 100%)',
  headerBackground: 'linear-gradient(180deg, #ffffff 0%, #f4f7fb 100%)',
  toolbarBackground: '#f8fafc',
  overlay: 'rgba(255, 255, 255, 0.88)',
  overlayStrong: 'rgba(255, 255, 255, 0.94)',
}

const DATE_PATTERN = /^(\d{4})[-/](\d{1,2})[-/](\d{1,2})/

function isIntradayPeriod(period: QuotePeriod): boolean {
  return period === '1min'
    || period === '5min'
    || period === '15min'
    || period === '30min'
    || period === '60min'
}

function getInitialVisibleBars(period: QuotePeriod): number {
  if (isIntradayPeriod(period)) return 240
  switch (period) {
    case 'day':
      return 360
    case 'week':
      return 180
    case 'month':
      return 120
    case 'quarter':
      return 80
    case 'year':
      return 60
    default:
      return 360
  }
}

function isChanAnalysis(value: unknown): value is ChanAnalysis {
  if (!value || typeof value !== 'object') return false
  return Array.isArray((value as ChanAnalysis).bi_list)
    && Array.isArray((value as ChanAnalysis).zhongshu_list)
    && Array.isArray((value as ChanAnalysis).bsp_list)
}

function pad(value: number): string {
  return String(value).padStart(2, '0')
}

function getDateParts(item: KLineItem): { year: number; month: number; day: number } {
  const matched = item.date.match(DATE_PATTERN)
  if (matched) {
    return {
      year: Number(matched[1]),
      month: Number(matched[2]),
      day: Number(matched[3]),
    }
  }

  const fallback = new Date(item.date_ms)
  return {
    year: fallback.getFullYear(),
    month: fallback.getMonth() + 1,
    day: fallback.getDate(),
  }
}

function getPeriodKey(item: KLineItem, period: QuotePeriod): string {
  const { year, month, day } = getDateParts(item)
  if (period === 'day') return `${year}-${pad(month)}-${pad(day)}`
  if (period === 'week') {
    const monday = new Date(year, month - 1, day)
    const weekday = monday.getDay() || 7
    monday.setDate(monday.getDate() - weekday + 1)
    return `${monday.getFullYear()}-${pad(monday.getMonth() + 1)}-${pad(monday.getDate())}`
  }
  if (period === 'month') return `${year}-${pad(month)}`
  if (period === 'quarter') return `${year}-Q${Math.ceil(month / 3)}`
  return String(year)
}

function normalizeKlines(klines: KLineItem[]): KLineItem[] {
  const byDate = new Map<string, KLineItem>()
  for (const item of klines) {
    if (
      !Number.isFinite(item.date_ms) ||
      !Number.isFinite(item.open) ||
      !Number.isFinite(item.high) ||
      !Number.isFinite(item.low) ||
      !Number.isFinite(item.close)
    ) {
      continue
    }
    byDate.set(item.date || String(item.date_ms), item)
  }
  return Array.from(byDate.values()).sort((a, b) => a.date_ms - b.date_ms)
}

function aggregateKlines(klines: KLineItem[], period: QuotePeriod): QuoteBar[] {
  const bars: QuoteBar[] = []

  for (const item of normalizeKlines(klines)) {
    const periodKey = getPeriodKey(item, period)
    const current = bars[bars.length - 1]
    if (!current || current.periodKey !== periodKey) {
      bars.push({
        ...item,
        periodKey,
        turnover: item.turnover,
      })
      continue
    }

    current.date = item.date
    current.date_ms = item.date_ms
    current.high = Math.max(current.high, item.high)
    current.low = Math.min(current.low, item.low)
    current.close = item.close
    current.volume += item.volume
    if (item.turnover !== undefined) {
      current.turnover = (current.turnover ?? 0) + item.turnover
    }
  }

  return bars
}

function calculateMovingAverage(klines: QuoteBar[], period: number): LineData[] {
  const result: LineData[] = []
  let sum = 0

  for (let index = 0; index < klines.length; index += 1) {
    sum += klines[index].close
    if (index >= period) {
      sum -= klines[index - period].close
    }
    if (index >= period - 1) {
      result.push({
        time: Math.floor(klines[index].date_ms / 1000) as Time,
        value: sum / period,
      })
    }
  }

  return result
}

function calculateEMA(values: number[], period: number): number[] {
  if (values.length === 0) return []
  const multiplier = 2 / (period + 1)
  const result = [values[0]]
  for (let index = 1; index < values.length; index += 1) {
    result.push((values[index] - result[index - 1]) * multiplier + result[index - 1])
  }
  return result
}

function calculateMACD(klines: QuoteBar[], colors: QuoteChartColors): {
  dif: LineData[]
  dea: LineData[]
  histogram: HistogramData[]
} {
  if (klines.length === 0) {
    return { dif: [], dea: [], histogram: [] }
  }

  const closes = klines.map((item) => item.close)
  const ema12 = calculateEMA(closes, 12)
  const ema26 = calculateEMA(closes, 26)
  const difValues = ema12.map((value, index) => value - ema26[index])
  const deaValues = calculateEMA(difValues, 9)
  const dif: LineData[] = []
  const dea: LineData[] = []
  const histogram: HistogramData[] = []

  for (let index = 0; index < klines.length; index += 1) {
    const time = Math.floor(klines[index].date_ms / 1000) as Time
    const macdValue = (difValues[index] - deaValues[index]) * 2
    dif.push({ time, value: difValues[index] })
    dea.push({ time, value: deaValues[index] })
    histogram.push({
      time,
      value: macdValue,
      color: macdValue >= 0 ? colors.macdUp : colors.macdDown,
    })
  }

  return { dif, dea, histogram }
}

function formatPrice(value: number): string {
  return value.toFixed(2)
}

function formatCompactNumber(value: number): string {
  if (!Number.isFinite(value)) return '-'
  if (Math.abs(value) >= 100_000_000) return `${(value / 100_000_000).toFixed(2)}亿`
  if (Math.abs(value) >= 10_000) return `${(value / 10_000).toFixed(2)}万`
  return String(Math.round(value))
}

function formatSigned(value: number, digits = 2): string {
  if (!Number.isFinite(value)) return '-'
  return `${value >= 0 ? '+' : ''}${value.toFixed(digits)}`
}

function getPeriodLabel(period: QuotePeriod): string {
  return PERIODS.find((item) => item.value === period)?.label ?? '日K'
}

class ZhongshuPrimitive implements ISeriesPrimitive<Time> {
  private boxes: ZhongshuBox[] = []
  private chart: SeriesAttachedParameter<Time>['chart'] | null = null
  private series: ISeriesApi<'Candlestick'> | null = null
  private requestUpdate: (() => void) | null = null
  private views: IPrimitivePaneView[]
  private colors: QuoteChartColors

  constructor(colors: QuoteChartColors) {
    this.colors = colors
    this.views = [{
      zOrder: () => 'top',
      renderer: (): IPrimitivePaneRenderer => ({
        draw: (target) => {
          if (!this.chart || !this.series || this.boxes.length === 0) return
          target.useMediaCoordinateSpace(({ context }) => {
            context.save()
            context.font = '10px sans-serif'
            context.textBaseline = 'top'

            for (const box of this.boxes) {
              const startX = this.chart?.timeScale().timeToCoordinate(box.startTime)
              const endX = this.chart?.timeScale().timeToCoordinate(box.endTime)
              const highY = this.series?.priceToCoordinate(box.high)
              const lowY = this.series?.priceToCoordinate(box.low)
              if (startX === null || startX === undefined
                || endX === null || endX === undefined
                || highY === null || highY === undefined
                || lowY === null || lowY === undefined) {
                continue
              }

              const rawLeft = Math.min(startX, endX)
              const rawWidth = Math.max(Math.abs(endX - startX), 1)
              const width = Math.max(rawWidth, 30)
              const left = rawLeft - (width - rawWidth) / 2
              const top = Math.min(highY, lowY)
              const height = Math.max(Math.abs(lowY - highY), 1)
              context.fillStyle = this.colors.chanZhongshuFill
              context.fillRect(left, top, width, height)
              context.strokeStyle = this.colors.chanZhongshu
              context.lineWidth = 2
              context.setLineDash([4, 3])
              context.strokeRect(left, top, width, height)
              context.setLineDash([])

              if (height > 8) {
                const midY = top + height / 2
                context.strokeStyle = this.colors.chanZhongshu
                context.lineWidth = 1
                context.setLineDash([2, 3])
                context.beginPath()
                context.moveTo(left, midY)
                context.lineTo(left + width, midY)
                context.stroke()
                context.setLineDash([])
              }

              context.fillStyle = this.colors.chanZhongshuText
              context.font = width > 62 ? 'bold 11px sans-serif' : 'bold 9px sans-serif'
              const labelY = height > 16 ? top + 3 : Math.max(2, top - 12)
              context.fillText(box.label, left + 3, labelY)
            }
            context.restore()
          })
        },
      }),
    }]
  }

  attached(param: SeriesAttachedParameter<Time>): void {
    this.chart = param.chart
    this.series = param.series as ISeriesApi<'Candlestick'>
    this.requestUpdate = param.requestUpdate
    this.requestUpdate()
  }

  detached(): void {
    this.chart = null
    this.series = null
    this.requestUpdate = null
  }

  paneViews(): readonly IPrimitivePaneView[] {
    return this.views
  }

  setBoxes(boxes: ZhongshuBox[]): void {
    this.boxes = boxes
    this.requestUpdate?.()
  }
}

export default function StockQuoteChart({
  stockCode,
  stockName,
  days = 1000,
  height = 620,
  defaultPeriod = 'day',
  defaultAdjust = 'forward',
  initialZoomFactor = 1,
  onAdjustChange,
  chanData,
}: StockQuoteChartProps) {
  const { mode } = useThemeMode()
  const colors = mode === 'dark' ? DARK_COLORS : LIGHT_COLORS
  const chartContainerRef = useRef<HTMLDivElement>(null)
  const chartRef = useRef<IChartApi | null>(null)
  const candleSeriesRef = useRef<ISeriesApi<'Candlestick'> | null>(null)
  const volumeSeriesRef = useRef<ISeriesApi<'Histogram'> | null>(null)
  const macdHistogramRef = useRef<ISeriesApi<'Histogram'> | null>(null)
  const macdDifRef = useRef<ISeriesApi<'Line'> | null>(null)
  const macdDeaRef = useRef<ISeriesApi<'Line'> | null>(null)
  const chanBiRef = useRef<ISeriesApi<'Line'> | null>(null)
  const chanMarkerPluginRef = useRef<ISeriesMarkersPluginApi<Time> | null>(null)
  const zhongshuPrimitiveRef = useRef<ZhongshuPrimitive | null>(null)
  const movingAverageRefs = useRef<Record<number, ISeriesApi<'Line'> | null>>({})
  const quoteMapRef = useRef<Map<number, QuoteBar>>(new Map())

  const [period, setPeriod] = useState<QuotePeriod>(defaultPeriod)
  const [adjust, setAdjust] = useState(defaultAdjust)
  const [hoveredBar, setHoveredBar] = useState<QuoteBar | null>(null)
  const [chartError, setChartError] = useState<string | null>(null)
  const [showMovingAverages, setShowMovingAverages] = useState(true)
  const [showChanOverlay, setShowChanOverlay] = useState(true)
  const intraday = isIntradayPeriod(period)

  const {
    data: quoteSource,
    isLoading,
    isFetching,
    isError,
    error,
    refetch,
  } = useQuery({
    queryKey: intraday
      ? ['stock-quote', period, stockCode, days, adjust]
      : ['chan-analysis', stockCode, days, adjust],
    queryFn: async () => {
      if (isIntradayPeriod(period)) {
        const klines = await fetchKLine(stockCode, { days, adjust, period })
        return { klines }
      }
      return fetchChanAnalysis(stockCode, { days, adjust })
    },
    staleTime: 60_000,
    retry: 1,
  })

  const { data: resolvedStockName } = useQuery({
    queryKey: ['stock-name', stockCode],
    queryFn: () => fetchStockName(stockCode),
    enabled: !!stockCode && !stockName,
    staleTime: 24 * 60 * 60 * 1000,
    retry: 1,
  })

  const normalizedKlines = useMemo(
    () => normalizeKlines(quoteSource?.klines ?? []),
    [quoteSource?.klines],
  )
  const effectiveChanData = chanData
    ?? (period === 'day' && isChanAnalysis(quoteSource) ? quoteSource : undefined)
  const bars = useMemo(
    () => isIntradayPeriod(period)
      ? normalizedKlines.map((item) => ({ ...item, periodKey: item.date }))
      : aggregateKlines(normalizedKlines, period),
    [normalizedKlines, period],
  )
  const displayStockName = stockName?.trim() || resolvedStockName?.name || ''
  const displayBar = hoveredBar ?? bars[bars.length - 1]
  const previousBar = displayBar
    ? bars[Math.max(0, bars.lastIndexOf(displayBar) - 1)]
    : undefined
  const change = displayBar && previousBar ? displayBar.close - previousBar.close : 0
  const changePercent = displayBar && previousBar && previousBar.close !== 0
    ? (change / previousBar.close) * 100
    : 0
  const isRising = change >= 0

  useEffect(() => {
    setPeriod(defaultPeriod)
    setAdjust(defaultAdjust)
    setHoveredBar(null)
  }, [stockCode, defaultPeriod, defaultAdjust])

  useEffect(() => {
    const container = chartContainerRef.current
    if (!container) return

    let chart: IChartApi | null = null

    const create = () => {
      if (!chartContainerRef.current) return

      try {
        chart = createChart(container, {
          autoSize: true,
          layout: {
            background: { type: ColorType.Solid, color: colors.background },
            textColor: colors.text,
            fontSize: 12,
          },
          grid: {
            vertLines: { color: colors.grid },
            horzLines: { color: colors.grid },
          },
          crosshair: {
            mode: CrosshairMode.Normal,
            vertLine: {
              color: 'rgba(88, 166, 255, 0.62)',
              width: 1,
              style: 2,
              labelBackgroundColor: colors.toolbar,
            },
            horzLine: {
              color: 'rgba(88, 166, 255, 0.62)',
              width: 1,
              style: 2,
              labelBackgroundColor: colors.toolbar,
            },
          },
          rightPriceScale: {
            borderColor: colors.border,
            scaleMargins: { top: 0.08, bottom: 0.08 },
          },
          timeScale: {
            borderColor: colors.border,
            timeVisible: false,
            secondsVisible: false,
            rightOffset: 5,
            barSpacing: 9,
            minBarSpacing: 2,
            fixLeftEdge: false,
            lockVisibleTimeRangeOnResize: true,
          },
          handleScroll: {
            mouseWheel: true,
            pressedMouseMove: true,
            horzTouchDrag: true,
            vertTouchDrag: false,
          },
          handleScale: {
            axisPressedMouseMove: true,
            mouseWheel: true,
            pinch: true,
          },
        })

        chartRef.current = chart

        const candleSeries = chart.addSeries(CandlestickSeries, {
          upColor: colors.up,
          downColor: colors.down,
          borderUpColor: colors.up,
          borderDownColor: colors.down,
          wickUpColor: colors.up,
          wickDownColor: colors.down,
          priceLineVisible: true,
          lastValueVisible: true,
        })
        candleSeriesRef.current = candleSeries
        const zhongshuPrimitive = new ZhongshuPrimitive(colors)
        candleSeries.attachPrimitive(zhongshuPrimitive)
        zhongshuPrimitiveRef.current = zhongshuPrimitive

        const volumeSeries = chart.addSeries(HistogramSeries, {
          priceFormat: { type: 'volume' },
          priceLineVisible: false,
          lastValueVisible: false,
        }, 1)
        volumeSeriesRef.current = volumeSeries

        const macdHistogram = chart.addSeries(HistogramSeries, {
          priceFormat: { type: 'price', precision: 4, minMove: 0.0001 },
          priceLineVisible: false,
          lastValueVisible: false,
        }, 2)
        macdHistogramRef.current = macdHistogram

        const macdDif = chart.addSeries(LineSeries, {
          color: colors.macdDif,
          lineWidth: 1,
          priceLineVisible: false,
          lastValueVisible: false,
          crosshairMarkerVisible: false,
        }, 2)
        macdDifRef.current = macdDif

        const macdDea = chart.addSeries(LineSeries, {
          color: colors.macdDea,
          lineWidth: 1,
          priceLineVisible: false,
          lastValueVisible: false,
          crosshairMarkerVisible: false,
        }, 2)
        macdDeaRef.current = macdDea

        window.requestAnimationFrame(() => {
          if (!chart || chartRef.current !== chart) return
          const panes = chart.panes()
          if (panes.length > 2) {
            panes[0].setStretchFactor(8)
            panes[1].setStretchFactor(1.5)
            panes[2].setStretchFactor(2.5)
          }
        })

        for (const movingAverage of MOVING_AVERAGES) {
          const lineSeries = chart.addSeries(LineSeries, {
            color: movingAverage.color,
            lineWidth: 1,
            priceLineVisible: false,
            lastValueVisible: false,
            crosshairMarkerVisible: false,
          })
          movingAverageRefs.current[movingAverage.period] = lineSeries
        }

        const chanBi = chart.addSeries(LineSeries, {
          color: colors.chanBi,
          lineWidth: 2,
          priceLineVisible: false,
          lastValueVisible: false,
          crosshairMarkerVisible: false,
        })
        chanBiRef.current = chanBi
        chanMarkerPluginRef.current = createSeriesMarkers(candleSeries, [])

        chart.subscribeCrosshairMove((param: MouseEventParams<Time>) => {
          if (!param.time) {
            setHoveredBar(null)
            return
          }
          const timestamp = Number(param.time)
          setHoveredBar(quoteMapRef.current.get(timestamp) ?? null)
        })

        setChartError(null)
      } catch (err: unknown) {
        console.error('行情图表初始化失败:', err)
        setChartError(err instanceof Error ? err.message : '行情图表初始化失败')
      }
    }

    create()
    return () => {
      if (chartRef.current) {
        chartRef.current.remove()
        chartRef.current = null
      }
      candleSeriesRef.current = null
      volumeSeriesRef.current = null
      macdHistogramRef.current = null
      macdDifRef.current = null
      macdDeaRef.current = null
      chanBiRef.current = null
      chanMarkerPluginRef.current = null
      zhongshuPrimitiveRef.current = null
      movingAverageRefs.current = {}
      quoteMapRef.current.clear()
    }
  }, [colors])

  useEffect(() => {
    const candleSeries = candleSeriesRef.current
    const volumeSeries = volumeSeriesRef.current
    const macdHistogram = macdHistogramRef.current
    const macdDif = macdDifRef.current
    const macdDea = macdDeaRef.current
    const chanBi = chanBiRef.current
    const chanMarkerPlugin = chanMarkerPluginRef.current
    const zhongshuPrimitive = zhongshuPrimitiveRef.current
    const chart = chartRef.current
    if (!candleSeries || !volumeSeries || !macdHistogram || !macdDif || !macdDea || !chanBi || !chanMarkerPlugin || !zhongshuPrimitive || !chart) return

    try {
      const quoteMap = new Map<number, QuoteBar>()
      const candleData: CandlestickData[] = []
      const volumeData: HistogramData[] = []

      for (const bar of bars) {
        const timestamp = Math.floor(bar.date_ms / 1000)
        const time = timestamp as Time
        quoteMap.set(timestamp, bar)
        candleData.push({
          time,
          open: bar.open,
          high: bar.high,
          low: bar.low,
          close: bar.close,
        })
        volumeData.push({
          time,
          value: bar.volume,
          color: bar.close >= bar.open ? colors.volumeUp : colors.volumeDown,
        })
      }

      candleSeries.setData(candleData)
      volumeSeries.setData(volumeData)
      const macd = calculateMACD(bars, colors)
      macdHistogram.setData(macd.histogram)
      macdDif.setData(macd.dif)
      macdDea.setData(macd.dea)
      for (const movingAverage of MOVING_AVERAGES) {
        movingAverageRefs.current[movingAverage.period]?.setData(
          showMovingAverages
            ? calculateMovingAverage(bars, movingAverage.period)
            : [],
        )
      }

      chanBi.setData([])
      chanMarkerPlugin.setMarkers([])
      zhongshuPrimitive.setBoxes([])

      if (effectiveChanData && period === 'day' && showChanOverlay) {
        const chanKlines = normalizeKlines(effectiveChanData.klines)
        const sortedBiList = [...(effectiveChanData.bi_list ?? [])].sort((a, b) => a.idx - b.idx)
        const biByIndex = new Map(sortedBiList.map((bi) => [bi.idx, bi]))
        const biData: LineData[] = []
        let lastBiTime: number | null = null
        const appendBiPoint = (time: number, value: number) => {
          const adjustedTime = lastBiTime !== null && time <= lastBiTime
            ? lastBiTime + 1
            : time
          biData.push({ time: adjustedTime as Time, value })
          lastBiTime = adjustedTime
        }

        for (const bi of sortedBiList) {
          if (bi.start_idx < 0 || bi.start_idx >= chanKlines.length) continue
          if (bi.end_idx < 0 || bi.end_idx >= chanKlines.length) continue
          appendBiPoint(
            Math.floor(chanKlines[bi.start_idx].date_ms / 1000),
            bi.start_price,
          )
          appendBiPoint(
            Math.floor(chanKlines[bi.end_idx].date_ms / 1000),
            bi.end_price,
          )
        }
        chanBi.setData(biData)

        const zhongshuBoxes: ZhongshuBox[] = []
        for (const zhongshu of effectiveChanData.zhongshu_list ?? []) {
          const startBi = biByIndex.get(zhongshu.start_idx)
          const endBi = biByIndex.get(zhongshu.end_idx)
          const startIndex = Math.max(0, startBi?.start_idx ?? zhongshu.start_idx)
          const endIndex = Math.min(
            endBi?.end_idx ?? zhongshu.end_idx,
            chanKlines.length - 1,
          )
          if (startIndex > endIndex) continue
          const startTime = Math.floor(chanKlines[startIndex].date_ms / 1000)
          const endTime = Math.max(
            startTime + 1,
            Math.floor(chanKlines[endIndex].date_ms / 1000),
          )
          zhongshuBoxes.push({
            startTime: startTime as Time,
            endTime: endTime as Time,
            high: zhongshu.high,
            low: zhongshu.low,
            label: `中枢${zhongshu.idx}`,
          })
        }
        zhongshuPrimitive.setBoxes(zhongshuBoxes)

        const markerByTime = new Map<number, SeriesMarker<Time>>()
        for (const bsp of effectiveChanData.bsp_list ?? []) {
          const normalizedDate = bsp.date
            .replace(/-/g, '')
            .replace(/\//g, '')
            .slice(0, 8)
          const matchedIndex = chanKlines.findIndex(
            (item) => item.date.replace(/-/g, '').replace(/\//g, '').slice(0, 8) === normalizedDate,
          )
          if (matchedIndex < 0) continue
          const timestamp = Math.floor(chanKlines[matchedIndex].date_ms / 1000)
          markerByTime.set(timestamp, {
            time: timestamp as Time,
            position: bsp.is_buy ? 'belowBar' : 'aboveBar',
            color: bsp.is_buy ? colors.chanBuy : colors.chanSell,
            shape: bsp.is_buy ? 'arrowUp' : 'arrowDown',
            text: `${bsp.is_buy ? '买' : '卖'}${bsp.type}`,
            size: 2,
          })
        }
        chanMarkerPlugin.setMarkers(
          Array.from(markerByTime.values()).sort(
            (a, b) => Number(a.time) - Number(b.time),
          ),
        )
      }

      quoteMapRef.current = quoteMap
      setHoveredBar(null)
      setChartError(null)
      chart.applyOptions({
        timeScale: {
          timeVisible: intraday,
          secondsVisible: false,
        },
      })
      const visibleBars = Math.max(
        30,
        Math.round(getInitialVisibleBars(period) / Math.max(initialZoomFactor, 0.25)),
      )
      if (bars.length > visibleBars) {
        chart.timeScale().setVisibleLogicalRange({
          from: bars.length - visibleBars,
          to: bars.length + 4,
        })
      } else {
        chart.timeScale().fitContent()
      }
    } catch (err: unknown) {
      console.error('行情图表渲染失败:', err)
      setChartError(err instanceof Error ? err.message : '行情图表渲染失败')
    }
  }, [bars, intraday, showMovingAverages, effectiveChanData, period, showChanOverlay, colors, initialZoomFactor])

  const zoomChart = useCallback((factor: number) => {
    const timeScale = chartRef.current?.timeScale()
    if (!timeScale) return
    const range = timeScale.getVisibleLogicalRange()
    if (!range) return

    const span = range.to - range.from
    const nextSpan = Math.max(12, Math.min(bars.length + 6, span * factor))
    const center = (range.from + range.to) / 2
    timeScale.setVisibleLogicalRange({
      from: center - nextSpan / 2,
      to: center + nextSpan / 2,
    })
  }, [bars.length])

  const resetZoom = useCallback(() => {
    chartRef.current?.timeScale().fitContent()
  }, [])

  const handleAdjustChange = (value: string) => {
    setAdjust(value)
    onAdjustChange?.(value)
  }

  const quoteColor = isRising ? colors.up : colors.down
  const errorMessage = isError
    ? error instanceof Error ? error.message : '行情数据加载失败'
    : chartError

  return (
    <div
      style={{
        height,
        width: '100%',
        display: 'flex',
        flexDirection: 'column',
        background: colors.shellBackground,
        border: `1px solid ${colors.border}`,
        borderRadius: 10,
        overflow: 'hidden',
        color: colors.text,
      }}
    >
      <div
        style={{
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'space-between',
          gap: 16,
          minHeight: 64,
          padding: '8px 12px',
          background: colors.headerBackground,
          borderBottom: `1px solid ${colors.border}`,
        }}
      >
        <div style={{ minWidth: 170 }}>
          <div style={{ display: 'flex', alignItems: 'baseline', gap: 8 }}>
            <span style={{ fontSize: 17, fontWeight: 700, letterSpacing: 0.2 }}>
              {displayStockName || stockCode}
            </span>
            {displayStockName && <span style={{ fontSize: 12, color: colors.muted }}>{stockCode}</span>}
          </div>
          <div style={{ marginTop: 4, fontSize: 11, color: colors.muted }}>
            {getPeriodLabel(period)}
            {!intraday && ` · ${ADJUST_OPTIONS.find((item) => item.value === adjust)?.label}`}
          </div>
        </div>

        <div style={{ display: 'flex', alignItems: 'baseline', gap: 10, flex: 1, minWidth: 0 }}>
          <span style={{ fontSize: 26, fontWeight: 700, fontFamily: 'monospace', color: quoteColor }}>
            {displayBar ? formatPrice(displayBar.close) : '--'}
          </span>
          <span style={{ fontSize: 13, fontFamily: 'monospace', color: quoteColor }}>
            {formatSigned(change)} {formatSigned(changePercent)}%
          </span>
        </div>

        <div
          style={{
            display: 'grid',
            gridTemplateColumns: 'repeat(5, minmax(64px, auto))',
            gap: '4px 14px',
            fontSize: 11,
            fontFamily: 'monospace',
          }}
        >
          <span style={{ color: colors.muted }}>开 <b style={{ color: colors.text }}>{displayBar ? formatPrice(displayBar.open) : '--'}</b></span>
          <span style={{ color: colors.muted }}>高 <b style={{ color: colors.up }}>{displayBar ? formatPrice(displayBar.high) : '--'}</b></span>
          <span style={{ color: colors.muted }}>低 <b style={{ color: colors.down }}>{displayBar ? formatPrice(displayBar.low) : '--'}</b></span>
          <span style={{ color: colors.muted }}>量 <b style={{ color: colors.text }}>{displayBar ? formatCompactNumber(displayBar.volume) : '--'}</b></span>
          <span style={{ color: colors.muted }}>额 <b style={{ color: colors.text }}>{displayBar?.turnover ? formatCompactNumber(displayBar.turnover) : '-'}</b></span>
        </div>
      </div>

      <div
        style={{
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'space-between',
          flexWrap: 'wrap',
          gap: 8,
          padding: '5px 10px',
          background: colors.toolbarBackground,
          borderBottom: `1px solid ${colors.border}`,
        }}
      >
        <div style={{ display: 'flex', alignItems: 'center', gap: 3 }}>
          {PERIODS.map((item) => {
            const selected = item.value === period
            return (
              <button
                key={item.value}
                type="button"
                onClick={() => {
                  setHoveredBar(null)
                  setPeriod(item.value)
                }}
                style={{
                  border: 0,
                  borderRadius: 4,
                  padding: '5px 10px',
                  cursor: 'pointer',
                  color: selected ? '#fff' : colors.muted,
                  background: selected ? '#1f6feb' : 'transparent',
                  fontSize: 12,
                  fontWeight: selected ? 600 : 400,
                }}
              >
                {item.label}
              </button>
            )
          })}
          {!intraday && (
            <Select
              size="small"
              variant="borderless"
              value={adjust}
              onChange={handleAdjustChange}
              options={ADJUST_OPTIONS}
              popupMatchSelectWidth={false}
              style={{ width: 82 }}
            />
          )}
        </div>

        <div style={{ display: 'flex', alignItems: 'center', gap: 12 }}>
          <div style={{ display: 'flex', alignItems: 'center', gap: 10, fontSize: 11 }}>
            <span style={{ display: 'inline-flex', alignItems: 'center', gap: 5, color: colors.muted }}>
              <Switch
                size="small"
                checked={showMovingAverages}
                onChange={setShowMovingAverages}
              />
              均线
            </span>
            {effectiveChanData && period === 'day' && (
              <Tooltip title={period === 'day' ? '显示笔、中枢和买卖点' : '缠论叠加仅支持日K'}>
                <span style={{ display: 'inline-flex', alignItems: 'center', gap: 5, color: colors.muted }}>
                  <Switch
                    size="small"
                    checked={showChanOverlay}
                    disabled={period !== 'day'}
                    onChange={setShowChanOverlay}
                  />
                  缠论
                </span>
              </Tooltip>
            )}
            {showMovingAverages && MOVING_AVERAGES.map((item) => (
              <span key={item.period} style={{ color: item.color }}>MA{item.period}</span>
            ))}
            {effectiveChanData && period === 'day' && showChanOverlay && (
              <>
                <span style={{ color: colors.chanBi }}>笔</span>
                <span style={{ color: colors.chanZhongshu }}>中枢</span>
                <span style={{ color: colors.chanBuy }}>买</span>
                <span style={{ color: colors.chanSell }}>卖</span>
              </>
            )}
            <span style={{ color: colors.muted }}>MACD(12,26,9)</span>
            <span style={{ color: colors.macdDif }}>DIF</span>
            <span style={{ color: colors.macdDea }}>DEA</span>
          </div>
          <div style={{ display: 'flex', alignItems: 'center', gap: 2 }}>
            <Tooltip title="缩小">
              <Button
                type="text"
                size="small"
                icon={<ZoomOutOutlined />}
                onClick={() => zoomChart(1.25)}
                style={{ color: colors.muted }}
              />
            </Tooltip>
            <Tooltip title="放大">
              <Button
                type="text"
                size="small"
                icon={<ZoomInOutlined />}
                onClick={() => zoomChart(0.8)}
                style={{ color: colors.muted }}
              />
            </Tooltip>
            <Tooltip title="显示全部">
              <Button
                type="text"
                size="small"
                icon={<ReloadOutlined />}
                onClick={resetZoom}
                style={{ color: colors.muted }}
              />
            </Tooltip>
          </div>
        </div>
      </div>

      <div style={{ position: 'relative', flex: 1, minHeight: 220 }}>
        <div ref={chartContainerRef} style={{ position: 'absolute', inset: 0 }} />

        {displayBar && (
          <div
            style={{
              position: 'absolute',
              top: 10,
              left: 12,
              zIndex: 3,
              display: 'flex',
              alignItems: 'center',
              flexWrap: 'wrap',
              gap: '6px 12px',
              maxWidth: 'calc(100% - 90px)',
              padding: '6px 9px',
              border: '1px solid rgba(139, 148, 158, 0.18)',
              borderRadius: 5,
              background: colors.overlay,
              backdropFilter: 'blur(4px)',
              color: colors.muted,
              fontFamily: 'monospace',
              fontSize: 11,
              pointerEvents: 'none',
            }}
          >
            <span style={{ color: colors.macdDea, fontWeight: 700 }}>{getPeriodLabel(period)}</span>
            <span>{displayBar.date}</span>
            <span>开 <b style={{ color: displayBar.close >= displayBar.open ? colors.up : colors.down }}>{formatPrice(displayBar.open)}</b></span>
            <span>高 <b style={{ color: colors.up }}>{formatPrice(displayBar.high)}</b></span>
            <span>低 <b style={{ color: colors.down }}>{formatPrice(displayBar.low)}</b></span>
            <span>收 <b style={{ color: displayBar.close >= displayBar.open ? colors.up : colors.down }}>{formatPrice(displayBar.close)}</b></span>
            <span>量 {formatCompactNumber(displayBar.volume)}</span>
          </div>
        )}

        {isFetching && (
          <div
            style={{
              position: 'absolute',
              top: 10,
              right: 72,
              zIndex: 4,
              padding: '3px 8px',
              borderRadius: 12,
              background: colors.overlayStrong,
              color: colors.muted,
              fontSize: 11,
            }}
          >
            <Spin size="small" style={{ marginRight: 6 }} />
            更新中
          </div>
        )}

        {isLoading && (
          <div
            style={{
              position: 'absolute',
              inset: 0,
              zIndex: 5,
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'center',
              background: colors.overlayStrong,
            }}
          >
            <Spin />
          </div>
        )}

        {errorMessage && !isLoading && (
          <div
            style={{
              position: 'absolute',
              inset: 0,
              zIndex: 6,
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'center',
              flexDirection: 'column',
              gap: 12,
              background: colors.background,
            }}
          >
            <Empty
              image={Empty.PRESENTED_IMAGE_SIMPLE}
              description={<span style={{ color: colors.muted }}>{errorMessage}</span>}
            />
            <Button size="small" onClick={() => refetch()}>重新加载</Button>
          </div>
        )}

        {!isLoading && !errorMessage && bars.length === 0 && (
          <div
            style={{
              position: 'absolute',
              inset: 0,
              zIndex: 6,
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'center',
              background: colors.background,
            }}
          >
            <Empty
              image={Empty.PRESENTED_IMAGE_SIMPLE}
              description={<span style={{ color: colors.muted }}>暂无行情数据</span>}
            />
          </div>
        )}
      </div>

      <div
        style={{
          display: 'flex',
          justifyContent: 'space-between',
          padding: '5px 12px',
          borderTop: `1px solid ${colors.border}`,
          background: colors.toolbarBackground,
          color: colors.muted,
          fontSize: 10,
        }}
      >
        <span>{bars.length} 根 {getPeriodLabel(period)} · 十字光标可查看历史数据</span>
        <span>滚轮缩放 · 拖动平移</span>
      </div>
    </div>
  )
}
