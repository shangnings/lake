import React, { useEffect, useRef, useState } from 'react'
import { createChart, ColorType, CrosshairMode, CandlestickSeries, LineSeries } from 'lightweight-charts'
import { fetchChanAnalysis } from '../api/chan'

export default function ChanDebugPage() {
  const containerRef = useRef<HTMLDivElement>(null)
  const [log, setLog] = useState<string[]>([])
  const [apiData, setApiData] = useState<any>(null)

  const addLog = (msg: string) => {
    setLog(prev => [...prev, `[${new Date().toLocaleTimeString()}] ${msg}`])
  }

  // Test 1: API call
  useEffect(() => {
    addLog('Step 1: Starting API fetch...')
    fetchChanAnalysis('601000', { days: 50 })
      .then(d => {
        setApiData(d)
        addLog('API OK: ' + d.klines?.length + ' klines, ' + d.bi_list?.length + ' bi')
      })
      .catch((e: any) => {
        addLog('API ERROR: ' + e.message)
      })
  }, [])

  // Test 2: Create chart with lightweight-charts (directly, no React wrappers)
  useEffect(() => {
    if (!apiData || !containerRef.current) return
    addLog('Step 2: API data received, creating chart...')

    const container = containerRef.current
    const rect = container.getBoundingClientRect()
    addLog('Container rect: width=' + rect.width + ' height=' + rect.height)

    if (rect.width <= 0 || rect.height <= 0) {
      addLog('ERROR: Container has 0 dimensions, cannot create chart')
      return
    }

    try {
      const chart = createChart(container, {
        width: rect.width,
        height: rect.height,
        layout: {
          background: { type: ColorType.Solid, color: '#0f0f1a' },
          textColor: '#d1d5db',
        },
        grid: {
          vertLines: { color: 'rgba(42, 46, 57, 0.4)' },
          horzLines: { color: 'rgba(42, 46, 57, 0.4)' },
        },
        rightPriceScale: {
          borderColor: '#1e1e30',
        },
        timeScale: {
          borderColor: '#1e1e30',
          timeVisible: true,
        },
      })
      addLog('Chart instance created: ' + typeof chart)

      const cs = chart.addSeries(CandlestickSeries, {
        upColor: '#26a69a',
        downColor: '#ef5350',
      })
      addLog('Candlestick series added')

      const data = (apiData.klines || []).map((k: any) => ({
        time: Math.floor(k.date_ms / 1000),
        open: k.open,
        high: k.high,
        low: k.low,
        close: k.close,
      }))
      cs.setData(data)
      addLog('Data set: ' + data.length + ' candles')

      chart.timeScale().fitContent()
      addLog('fitContent called — chart should now be visible!')

      // Check canvas exists in DOM
      setTimeout(() => {
        const canvases = container.querySelectorAll('canvas')
        addLog('Canvas elements in DOM: ' + canvases.length)
        for (let i = 0; i < canvases.length; i++) {
          const c = canvases[i] as HTMLCanvasElement
          addLog('Canvas ' + i + ': w=' + c.width + ' h=' + c.height + ' display=' + getComputedStyle(c).display)
        }
      }, 100)
    } catch (e: any) {
      addLog('Chart creation FAILED: ' + e.message)
    }
  }, [apiData])

  return (
    <div style={{ padding: 20, height: '100vh', display: 'flex', flexDirection: 'column', background: '#0a0a1a' }}>
      <h1 style={{ color: '#fff', margin: '0 0 16px 0' }}>ChanChart Debug</h1>

      {/* Logs */}
      <div style={{
        background: '#1a1a2e',
        border: '1px solid #333',
        borderRadius: 8,
        padding: 12,
        fontFamily: 'monospace',
        fontSize: 12,
        marginBottom: 16,
        maxHeight: 200,
        overflow: 'auto',
        color: '#888',
      }}>
        {log.length === 0 ? '(no logs yet)' : log.map((l, i) => <div key={i}>{l}</div>)}
      </div>

      <div style={{ display: 'flex', gap: 20, flex: 1 }}>
        {/* Chart area — explicit 800x500 so we know dimensions */}
        <div style={{ width: 800, height: 500, border: '2px solid blue', flexShrink: 0 }}>
          <div ref={containerRef} style={{ width: '100%', height: '100%' }} />
        </div>

        {/* API data preview */}
        <div style={{ flex: 1, whiteSpace: 'pre-wrap', background: '#0a0a1a', border: '1px solid #333', borderRadius: 8, padding: 12, fontSize: 12, fontFamily: 'monospace', overflow: 'auto' }}>
          {apiData ? JSON.stringify(apiData, null, 2).substring(0, 3000) : '(waiting for API)'}
        </div>
      </div>
    </div>
  )
}
