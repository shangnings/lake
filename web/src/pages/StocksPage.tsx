import React, { useState } from 'react'
import { Typography, Table, Button, Space, Tag, message, Spin, Tooltip, Modal, Input, Select, Segmented } from 'antd'
import { RedoOutlined, StarOutlined } from '@ant-design/icons'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { fetchStocksByMarket, searchStocks, updateAllStocks } from '../api/stocks'
import { addWatchlist } from '../api/watchlist'
import { fetchSectors } from '../api/sectors'
import IframeViewer from '../components/IframeViewer'
import type { Stock, Platform } from '../types'

const { Title } = Typography
type StockBrowseMode = 'market' | 'search'

export default function StocksPage() {
  const queryClient = useQueryClient()
  const [selectedStock, setSelectedStock] = useState<string | null>(null)
  const platform: Platform = 'tonghuashun'
  const [mode, setMode] = useState<StockBrowseMode>('market')
  const [searchInput, setSearchInput] = useState('')
  const [submittedKeyword, setSubmittedKeyword] = useState('')
  const [market, setMarket] = useState('')
  const [page, setPage] = useState(1)
  const [size] = useState(20)
  const [addingStock, setAddingStock] = useState<string | null>(null)

  const marketQuery = useQuery({
    queryKey: ['stocks', 'market', market, page, size],
    queryFn: () => fetchStocksByMarket(market, page, size),
    enabled: mode === 'market',
  })

  const searchQuery = useQuery({
    queryKey: ['stocks', 'search', submittedKeyword, page, size],
    queryFn: () => searchStocks(submittedKeyword, page, size),
    enabled: mode === 'search' && submittedKeyword !== '',
  })

  const data = mode === 'market' ? marketQuery.data : searchQuery.data
  const isLoading = mode === 'market'
    ? marketQuery.isLoading
    : submittedKeyword !== '' && searchQuery.isLoading
  const stocks = data?.items || []
  const total = data?.total || 0

  const { data: sectors } = useQuery({ queryKey: ['sectors'], queryFn: fetchSectors })

  const addWatchMut = useMutation({
    mutationFn: (data: { stock_code: string; full_code: string; stock_name: string }) => addWatchlist(data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['watchlist'] })
      message.success('已添加自选')
      setAddingStock(null)
    },
    onError: (err: Error) => {
      message.warning(err.message || '添加失败（可能已存在）')
      setAddingStock(null)
    },
  })

  const updateMut = useMutation({
    mutationFn: updateAllStocks,
    onMutate: () => {
      queryClient.cancelQueries({ queryKey: ['stocks'] })
    },
    onSuccess: (res) => {
      queryClient.invalidateQueries({ queryKey: ['stocks'] })
      message.success(res.message)
    },
    onError: (err: Error) => {
      message.error(err.message || '更新失败')
    },
  })

  const handleUpdate = () => {
    Modal.confirm({
      title: '更新股票数据',
      content: '确定要重新拉取股票数据吗？这将更新完整 A 股代码表（含北交所）及股票名称。',
      onOk: () => updateMut.mutate(),
    })
  }

  const handleSearchInputChange = (value: string) => {
    setSearchInput(value)
    if (value === '') {
      setSubmittedKeyword('')
      setPage(1)
    }
  }

  const handleSearch = (value: string) => {
    setSubmittedKeyword(value.trim())
    setSearchInput(value)
    setPage(1)
  }

  const handleMarketChange = (value: string) => {
    setMarket(value)
    setPage(1)
  }

  const handleModeChange = (value: string | number) => {
    setMode(value as StockBrowseMode)
    setSearchInput('')
    setSubmittedKeyword('')
    setPage(1)
    setSelectedStock(null)
  }

  const columns = [
    { title: '股票代码', dataIndex: 'code', width: 100 },
    { title: '股票名称', dataIndex: 'name' },
    {
      title: '类型',
      dataIndex: 'instrument_type',
      width: 80,
      render: (value: string) => (
        <Tag color={value === 'index' ? 'gold' : value === 'etf' ? 'cyan' : 'blue'}>
          {value === 'index' ? '指数' : value === 'etf' ? 'ETF' : '股票'}
        </Tag>
      ),
    },
    { title: '所属市场', dataIndex: 'market', width: 80 },
    {
      title: '状态',
      dataIndex: 'status',
      width: 80,
      render: (v: string) => <Tag color={v === 'active' ? 'success' : 'default'}>{v === 'active' ? '活跃' : v}</Tag>,
    },
    {
      title: '操作',
      width: 280,
      render: (_: any, r: Stock) => (
        <Space>
          <Button type="primary" size="small" onClick={() => setSelectedStock(selectedStock === r.code ? null : r.code)}>
            详情
          </Button>
          <Tooltip title="添加自选">
            <Button
              size="small"
              icon={<StarOutlined />}
              loading={addingStock === r.code}
              onClick={() => {
                setAddingStock(r.code)
                addWatchMut.mutate({ stock_code: r.code, full_code: r.full_code || '', stock_name: r.name })
              }}
            >
              自选
            </Button>
          </Tooltip>
        </Space>
      ),
    },
  ]

  if (isLoading) return <Spin size="large" style={{ display: 'block', marginTop: 120 }} />

  return (
    <div>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 20 }}>
        <Title level={4} style={{ margin: 0 }}>股票列表</Title>
        <Button
          type="primary"
          icon={<RedoOutlined />}
          onClick={handleUpdate}
          loading={updateMut.isPending}
          disabled={updateMut.isPending}
        >
          更新股票数据
        </Button>
      </div>

      <div style={{ background: 'var(--app-surface)', borderRadius: 12, padding: 24, boxShadow: 'var(--app-shadow)' }}>
        <div style={{ display: 'flex', gap: 24 }}>
          <div style={{ flex: 1, minWidth: 0 }}>
            <div style={{ display: 'flex', gap: 12, marginBottom: 16 }}>
              <Segmented
                value={mode}
                onChange={handleModeChange}
                options={[
                  { value: 'market', label: '市场筛选' },
                  { value: 'search', label: '名称/代码搜索' },
                ]}
              />
              {mode === 'market' ? (
                <Select
                  value={market}
                  onChange={handleMarketChange}
                  style={{ width: 170 }}
                  options={[
                    { value: '', label: '全部市场' },
                    { value: 'SH', label: '沪市 SH' },
                    { value: 'SZ', label: '深市 SZ' },
                    { value: 'BJ', label: '北交所 BJ' },
                  ]}
                />
              ) : (
                <Input.Search
                  placeholder="在全部市场中搜索股票名称或代码..."
                  allowClear
                  enterButton="搜索"
                  value={searchInput}
                  onChange={(e) => handleSearchInputChange(e.target.value)}
                  onSearch={handleSearch}
                  loading={searchQuery.isFetching}
                  style={{ flex: 1, maxWidth: 520 }}
                />
              )}
            </div>
            <Table
              dataSource={stocks}
              columns={columns}
              rowKey="id"
              locale={{
                emptyText: mode === 'search' && submittedKeyword === ''
                  ? '请输入股票名称或代码，然后点击搜索'
                  : '暂无匹配股票',
              }}
              pagination={{
                current: page,
                pageSize: size,
                total,
                showSizeChanger: true,
                showTotal: (t) => `共 ${t} 只`,
                onChange: (p) => setPage(p),
              }}
              size="middle"
            />
          </div>
          {selectedStock && (
            <IframeViewer
              stockCode={selectedStock}
              platform={platform}
            />
          )}
        </div>
      </div>
    </div>
  )
}
