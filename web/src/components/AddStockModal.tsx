import React, { useEffect, useRef, useState } from 'react'
import { Alert, Button, Input, Modal, Space, Table, Tag } from 'antd'
import type { TableColumnsType } from 'antd'
import { PlusOutlined, SearchOutlined } from '@ant-design/icons'
import { searchStocks } from '../api/stocks'
import type { Stock } from '../types'

interface Props {
  open: boolean
  onClose: () => void
  existingCodes: Set<string>
  onAdd: (stock: Stock) => Promise<void>
}

const PAGE_SIZE = 20

export default function AddStockModal({ open, onClose, existingCodes, onAdd }: Props) {
  const [searchInput, setSearchInput] = useState('')
  const [submittedKeyword, setSubmittedKeyword] = useState('')
  const [results, setResults] = useState<Stock[]>([])
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [searching, setSearching] = useState(false)
  const [searchError, setSearchError] = useState('')
  const [hasSearched, setHasSearched] = useState(false)
  const [addingCode, setAddingCode] = useState<string | null>(null)
  const [addedCodes, setAddedCodes] = useState<Set<string>>(new Set())
  const requestID = useRef(0)

  useEffect(() => {
    if (open) return
    requestID.current += 1
    setSearchInput('')
    setSubmittedKeyword('')
    setResults([])
    setTotal(0)
    setPage(1)
    setSearching(false)
    setSearchError('')
    setHasSearched(false)
    setAddingCode(null)
    setAddedCodes(new Set())
  }, [open])

  const runSearch = async (targetPage = 1, keyword = searchInput.trim()) => {
    if (!keyword) {
      setSubmittedKeyword('')
      setResults([])
      setTotal(0)
      setHasSearched(false)
      setSearchError('')
      return
    }

    const currentRequest = requestID.current + 1
    requestID.current = currentRequest
    setSearching(true)
    setSearchError('')
    try {
      const response = await searchStocks(keyword, targetPage, PAGE_SIZE)
      if (currentRequest !== requestID.current) return
      setResults(response.items)
      setTotal(response.total)
      setSubmittedKeyword(keyword)
      setPage(targetPage)
      setHasSearched(true)
    } catch (err) {
      if (currentRequest !== requestID.current) return
      setResults([])
      setTotal(0)
      setHasSearched(true)
      setSearchError(err instanceof Error ? err.message : '搜索失败')
    } finally {
      if (currentRequest === requestID.current) {
        setSearching(false)
      }
    }
  }

  const handleAdd = async (stock: Stock) => {
    if (existingCodes.has(stock.code) || addedCodes.has(stock.code)) return
    setAddingCode(stock.code)
    try {
      await onAdd(stock)
      setAddedCodes((current) => {
        const next = new Set(current)
        next.add(stock.code)
        return next
      })
    } catch {
      // 父组件 mutation 已统一展示错误信息。
    } finally {
      setAddingCode(null)
    }
  }

  const columns: TableColumnsType<Stock> = [
    {
      title: '代码',
      dataIndex: 'code',
      width: 110,
      render: (value: string) => <span style={{ fontFamily: 'monospace' }}>{value}</span>,
    },
    { title: '名称', dataIndex: 'name' },
    {
      title: '市场',
      dataIndex: 'market',
      width: 90,
      render: (value: string) => (
        <Tag color={value === 'SH' ? 'blue' : value === 'SZ' ? 'green' : 'orange'}>{value || '-'}</Tag>
      ),
    },
    {
      title: '状态',
      dataIndex: 'status',
      width: 90,
      render: (value: string) => (
        <Tag color={value === 'active' ? 'success' : 'default'}>{value === 'active' ? '正常' : value}</Tag>
      ),
    },
    {
      title: '操作',
      width: 100,
      render: (_, stock) => {
        const added = existingCodes.has(stock.code) || addedCodes.has(stock.code)
        return (
          <Button
            type={added ? 'default' : 'primary'}
            size="small"
            icon={added ? undefined : <PlusOutlined />}
            disabled={added}
            loading={addingCode === stock.code}
            onClick={() => handleAdd(stock)}
          >
            {added ? '已添加' : '添加'}
          </Button>
        )
      },
    },
  ]

  return (
    <Modal
      title="搜索添加自选股票"
      open={open}
      width={760}
      onCancel={onClose}
      footer={<Button onClick={onClose}>完成</Button>}
      destroyOnClose={false}
    >
      <Space.Compact style={{ width: '100%', margin: '8px 0 16px' }}>
        <Input
          prefix={<SearchOutlined />}
          placeholder="输入股票名称、代码或完整代码"
          allowClear
          value={searchInput}
          onChange={(e) => {
            setSearchInput(e.target.value)
            if (!e.target.value) {
              void runSearch(1, '')
            }
          }}
          onPressEnter={() => void runSearch(1)}
        />
        <Button type="primary" loading={searching} onClick={() => void runSearch(1)}>
          搜索
        </Button>
      </Space.Compact>

      {searchError && <Alert type="error" showIcon message={searchError} style={{ marginBottom: 12 }} />}

      <Table
        dataSource={results}
        columns={columns}
        rowKey="code"
        size="middle"
        loading={searching}
        locale={{
          emptyText: !hasSearched
            ? '输入股票名称或代码，点击搜索后添加'
            : '未找到匹配股票',
        }}
        pagination={{
          current: page,
          pageSize: PAGE_SIZE,
          total,
          showSizeChanger: false,
          showTotal: (count) => `共 ${count} 只`,
          onChange: (nextPage) => void runSearch(nextPage, submittedKeyword),
        }}
      />
    </Modal>
  )
}
