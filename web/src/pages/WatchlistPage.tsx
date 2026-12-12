import React, { useState, useEffect } from 'react'
import { Button, Input, message, Spin, Tooltip } from 'antd'
import {
  PlusOutlined,
  DeleteOutlined,
  SearchOutlined,
  MenuFoldOutlined,
  MenuUnfoldOutlined,
  ExportOutlined,
} from '@ant-design/icons'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { fetchWatchlist, addWatchlist, removeWatchlist, clearWatchlist } from '../api/watchlist'
import AddStockModal from '../components/AddStockModal'
import StockQuoteChart from '../components/StockQuoteChart'
import { getPlatformUrl } from '../utils/marketLinks'
import type { Platform, Stock } from '../types'

const WORKSPACE_COLORS = {
  background: 'var(--app-workspace-bg)',
  panel: 'var(--app-workspace-panel)',
  border: 'var(--app-workspace-border)',
  text: 'var(--app-text)',
  muted: 'var(--app-muted)',
  accent: '#38bdf8',
  accentSoft: 'var(--app-workspace-accent-soft)',
}

const EXTERNAL_PLATFORMS: Array<{ key: Platform; label: string }> = [
  { key: 'tonghuashun', label: '同花顺' },
  { key: 'eastmoney', label: '东方财富' },
  { key: 'xueqiu', label: '雪球' },
]

export default function WatchlistPage() {
  const queryClient = useQueryClient()
  const [selectedStock, setSelectedStock] = useState<string | null>(null)
  const [modalOpen, setModalOpen] = useState(false)
  const [searchInput, setSearchInput] = useState('')
  const [appliedSearch, setAppliedSearch] = useState('')
  const [chartKey, setChartKey] = useState(0)
  const [sidebarCollapsed, setSidebarCollapsed] = useState(false)

  const { data: list = [], isLoading } = useQuery({
    queryKey: ['watchlist'],
    queryFn: fetchWatchlist,
  })

  // 默认选中列表第一个
  useEffect(() => {
    if (list.length > 0 && !selectedStock) {
      setSelectedStock(list[0].stock_code)
    }
    if (list.length === 0) {
      setSelectedStock(null)
    }
  }, [list, selectedStock])

  const addMut = useMutation({
    mutationFn: (stockCode: string) => addWatchlist({ stock_code: stockCode }),
    onSuccess: (_, stockCode) => {
      queryClient.invalidateQueries({ queryKey: ['watchlist'] })
      setSelectedStock(stockCode)
      setChartKey((current) => current + 1)
      message.success('添加成功')
    },
    onError: (err: Error) => message.error(err.message),
  })

  const removeMut = useMutation({
    mutationFn: removeWatchlist,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['watchlist'] })
      message.success('已移除')
    },
  })

  const clearMut = useMutation({
    mutationFn: clearWatchlist,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['watchlist'] })
      setSelectedStock(null)
      setSearchInput('')
      setAppliedSearch('')
      message.success('已清空')
    },
  })

  const filtered = list.filter(
    (item) => item.stock_code.includes(appliedSearch) || item.stock_name.includes(appliedSearch),
  )

  const handleSearchInputChange = (value: string) => {
    setSearchInput(value)
    if (value === '') {
      setAppliedSearch('')
    }
  }

  const handleSearch = () => {
    setAppliedSearch(searchInput.trim())
  }

  // 切换股票或 tab 时重置图表，确保重新加载数据
  const handleStockSelect = (code: string) => {
    setSelectedStock(code)
    setChartKey(prev => prev + 1)
  }

  if (isLoading) return <Spin size="large" style={{ display: 'block', marginTop: 120 }} />
  const selectedItem = list.find((item) => item.stock_code === selectedStock)

  // 右侧内容
  const renderContent = () => {
    if (!selectedStock) {
      return (
        <div style={{
          height: '100%',
          display: 'flex',
          flexDirection: 'column',
          alignItems: 'center',
          justifyContent: 'center',
          color: WORKSPACE_COLORS.muted,
          background: `radial-gradient(circle at 50% 45%, ${WORKSPACE_COLORS.accentSoft}, transparent 32%)`,
        }}>
          <div style={{ fontSize: 58, fontWeight: 800, color: 'var(--app-workspace-watermark)', marginBottom: 12 }}>缠</div>
          <div style={{ color: WORKSPACE_COLORS.text, fontSize: 16, fontWeight: 650 }}>选择一只自选股票</div>
          <div style={{ marginTop: 6, fontSize: 12 }}>查看笔、中枢和买卖点的完整行情结构</div>
        </div>
      )
    }
    return (
      <StockQuoteChart
        key={chartKey}
        stockCode={selectedStock}
        stockName={selectedItem?.stock_name}
        height="100%"
        initialZoomFactor={2}
      />
    )
  }

  return (
    <div
      style={{
        height: '100%',
        minHeight: 0,
        display: 'flex',
        flexDirection: 'column',
        overflow: 'hidden',
        background: WORKSPACE_COLORS.background,
        border: `1px solid ${WORKSPACE_COLORS.border}`,
        borderRadius: 12,
        boxShadow: 'var(--app-shadow)',
      }}
    >
      <div
        style={{
          height: 54,
          flexShrink: 0,
          display: 'flex',
          alignItems: 'center',
          gap: 12,
          padding: '0 12px',
          background: 'var(--app-workspace-top)',
          borderBottom: `1px solid ${WORKSPACE_COLORS.border}`,
        }}
      >
        <Tooltip title={sidebarCollapsed ? '展开自选列表' : '收起自选列表'}>
          <Button
            type="text"
            size="small"
            icon={sidebarCollapsed ? <MenuUnfoldOutlined /> : <MenuFoldOutlined />}
            onClick={() => setSidebarCollapsed((value) => !value)}
            style={{ color: WORKSPACE_COLORS.muted }}
          />
        </Tooltip>

        <div style={{ display: 'flex', alignItems: 'baseline', gap: 10, minWidth: 0 }}>
          <span style={{ color: WORKSPACE_COLORS.text, fontSize: 16, fontWeight: 700, whiteSpace: 'nowrap' }}>
            自选
          </span>
          {selectedItem && (
            <span style={{ color: WORKSPACE_COLORS.muted, fontSize: 12, whiteSpace: 'nowrap' }}>
              {selectedItem.stock_name}
              <span style={{ marginLeft: 6, fontFamily: 'monospace', color: '#a9bad0' }}>{selectedItem.stock_code}</span>
            </span>
          )}
        </div>

        {selectedStock && (
          <div style={{ display: 'flex', alignItems: 'center', gap: 5, marginLeft: 10 }}>
            {EXTERNAL_PLATFORMS.map((platform) => (
              <a
                key={platform.key}
                href={getPlatformUrl(platform.key, selectedStock)}
                target="_blank"
                rel="noopener noreferrer"
                style={{
                  display: 'inline-flex',
                  alignItems: 'center',
                  gap: 4,
                  padding: '5px 10px',
                  borderRadius: 6,
                  color: WORKSPACE_COLORS.muted,
                  border: '1px solid transparent',
                  fontSize: 12,
                  textDecoration: 'none',
                  transition: 'all 0.2s',
                }}
              >
                {platform.label}
                <ExportOutlined style={{ fontSize: 10 }} />
              </a>
            ))}
          </div>
        )}

      </div>

      <div style={{ flex: 1, minHeight: 0, display: 'flex', overflow: 'hidden' }}>
        {!sidebarCollapsed && (
          <aside
            style={{
              width: 268,
              flexShrink: 0,
              display: 'flex',
              flexDirection: 'column',
              padding: 10,
              background: WORKSPACE_COLORS.panel,
              borderRight: `1px solid ${WORKSPACE_COLORS.border}`,
            }}
          >
            <div style={{ display: 'flex', gap: 6, marginBottom: 8, flexShrink: 0 }}>
              <Input
                className="watchlist-dark-input"
                prefix={<SearchOutlined style={{ color: '#65778f' }} />}
                placeholder="代码或名称"
                allowClear
                value={searchInput}
                onChange={(e) => handleSearchInputChange(e.target.value)}
                style={{ flex: 1, minWidth: 0 }}
                size="small"
              />
              <Button
                size="small"
                onClick={handleSearch}
                style={{
                  color: 'var(--app-text)',
                  borderColor: 'var(--app-border)',
                  background: 'var(--app-workspace-button-bg)',
                }}
              >
                搜索
              </Button>
            </div>

            <div style={{
              display: 'flex',
              alignItems: 'center',
              gap: 6,
              marginBottom: 9,
              flexShrink: 0,
            }}>
              <span style={{ color: WORKSPACE_COLORS.muted, fontSize: 11 }}>
                自选 {filtered.length}
                {filtered.length !== list.length && ` / ${list.length}`}
              </span>
              <Button
                type="primary"
                size="small"
                icon={<PlusOutlined />}
                onClick={() => setModalOpen(true)}
                style={{ marginLeft: 'auto' }}
              >
                添加
              </Button>
              <Button
                size="small"
                danger
                onClick={() => clearMut.mutate()}
                loading={clearMut.isPending}
                style={{ background: 'var(--app-workspace-danger-bg)', borderColor: 'var(--app-workspace-danger-border)' }}
              >
                清空
              </Button>
            </div>

            {filtered.length === 0 ? (
              <div style={{ padding: '56px 12px', textAlign: 'center', color: WORKSPACE_COLORS.muted, fontSize: 12 }}>
                {list.length === 0 ? '暂无自选股票' : '没有匹配的自选股票'}
              </div>
            ) : (
              <div style={{ flex: 1, minHeight: 0, overflow: 'auto' }}>
                {filtered.map((item) => {
                  const active = selectedStock === item.stock_code
                  return (
                    <div
                      key={item.id}
                      onClick={() => handleStockSelect(item.stock_code)}
                      style={{
                        position: 'relative',
                        display: 'flex',
                        alignItems: 'center',
                        gap: 8,
                        padding: '9px 8px 9px 11px',
                        marginBottom: 3,
                        borderRadius: 7,
                        cursor: 'pointer',
                        background: active ? 'var(--app-workspace-active-row)' : 'transparent',
                        boxShadow: active ? 'inset 0 0 0 1px var(--app-workspace-active-row-border)' : 'none',
                      }}
                    >
                      {active && (
                        <span style={{
                          position: 'absolute',
                          left: 0,
                          top: 8,
                          bottom: 8,
                          width: 2,
                          borderRadius: 2,
                          background: WORKSPACE_COLORS.accent,
                        }} />
                      )}
                      <div style={{ flex: 1, minWidth: 0 }}>
                        <div style={{
                          overflow: 'hidden',
                          textOverflow: 'ellipsis',
                          whiteSpace: 'nowrap',
                          color: active ? 'var(--app-workspace-active-row-text)' : 'var(--app-workspace-row-text)',
                          fontSize: 13,
                          fontWeight: active ? 650 : 520,
                        }}>
                          {item.stock_name}
                        </div>
                        <div style={{
                          marginTop: 2,
                          color: active ? 'var(--app-workspace-active-code)' : 'var(--app-workspace-row-code)',
                          fontFamily: 'monospace',
                          fontSize: 10,
                        }}>
                          {item.stock_code}
                        </div>
                      </div>
                      <Button
                        type="text"
                        size="small"
                        danger
                        icon={<DeleteOutlined />}
                        onClick={(event) => {
                          event.stopPropagation()
                          removeMut.mutate(item.id)
                        }}
                        style={{ opacity: active ? 1 : 0.55 }}
                      />
                    </div>
                  )
                })}
              </div>
            )}
          </aside>
        )}

        <main style={{ flex: 1, minWidth: 0, minHeight: 0, display: 'flex', flexDirection: 'column', background: 'var(--app-workspace-main)' }}>
          <div style={{ flex: 1, minHeight: 0, overflow: 'hidden', position: 'relative' }}>
            {renderContent()}
          </div>
        </main>
      </div>

      <AddStockModal
        open={modalOpen}
        onClose={() => setModalOpen(false)}
        existingCodes={new Set(list.map((item) => item.stock_code))}
        onAdd={(stock: Stock) => addMut.mutateAsync(stock.code)}
      />
    </div>
  )
}
