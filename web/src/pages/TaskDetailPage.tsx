import React, { useState, useEffect } from 'react'
import { Typography, Table, Button, message, Spin } from 'antd'
import { StarOutlined, ArrowLeftOutlined } from '@ant-design/icons'
import { useQuery, useMutation } from '@tanstack/react-query'
import { useParams, useNavigate } from 'react-router-dom'
import { fetchTaskResults } from '../api/tasks'
import { addWatchlist } from '../api/watchlist'
import IframeViewer from '../components/IframeViewer'
import type { TaskResult, Platform } from '../types'

const { Title } = Typography

export default function TaskDetailPage() {
  const { id } = useParams<{ id: string }>()
  const navigate = useNavigate()
  const taskId = Number(id)
  const [selectedStock, setSelectedStock] = useState<string | null>(null)
  const platform: Platform = 'tonghuashun'
  const [page, setPage] = useState(1)
  const pageSize = 20
  const [addingStock, setAddingStock] = useState<string | null>(null)

  const { data: taskData, isLoading } = useQuery({
    queryKey: ['taskDetail', taskId, page],
    queryFn: () => fetchTaskResults(taskId, page, pageSize),
    enabled: !!taskId,
  })

  const results = taskData?.results || []
  const total = taskData?.total_results || 0

  // 默认选中列表第一个
  useEffect(() => {
    setSelectedStock(null)
    setPage(1)
  }, [taskId])

  useEffect(() => {
    if (results.length > 0 && !selectedStock) {
      setSelectedStock(results[0].stock_code)
    }
    if (results.length === 0) {
      setSelectedStock(null)
    }
  }, [results])

  const addMut = useMutation({
    mutationFn: (data: { stock_code: string; full_code: string; stock_name: string }) => addWatchlist(data),
    onSuccess: () => {
      message.success('已添加自选')
      setAddingStock(null)
    },
    onError: (err: Error) => {
      message.warning(err.message || '添加失败')
      setAddingStock(null)
    },
  })

  const columns = [
    { title: '完整代码', dataIndex: 'full_code', width: 130 },
    { title: '股票名称', dataIndex: 'stock_name', width: 100 },
    {
      title: '操作', width: 80,
      render: (_: any, r: TaskResult) => (
        <Button
          size="small"
          icon={<StarOutlined />}
          loading={addingStock === r.stock_code}
          onClick={(e) => {
            e.stopPropagation()
            setAddingStock(r.stock_code)
            addMut.mutate({ stock_code: r.stock_code, full_code: r.full_code || '', stock_name: r.stock_name })
          }}
        >
          自选
        </Button>
      ),
    },
  ]

  const emptyContent = total === 0 && !isLoading ? (
    <div style={{
      background: 'var(--app-surface)', borderRadius: 12, boxShadow: 'var(--app-shadow)',
      flex: 1, display: 'flex', alignItems: 'center', justifyContent: 'center',
        color: 'var(--app-muted)', fontSize: 14,
    }}>
      暂无选股结果，请先执行任务
    </div>
  ) : null

  return (
    <div style={{ height: '100%', display: 'flex', flexDirection: 'column' }}>
      <div style={{ display: 'flex', alignItems: 'center', gap: 12, marginBottom: 12, flexShrink: 0 }}>
        <Button type="text" icon={<ArrowLeftOutlined />} onClick={() => navigate('/tasks')} />
        <Title level={4} style={{ margin: 0 }}>任务 #{taskId} 选股结果</Title>
        <span style={{ color: 'var(--app-muted)', fontSize: 13 }}>共 {total} 条</span>
      </div>

      {emptyContent ? emptyContent : (
        <div style={{
          background: 'var(--app-surface)', borderRadius: 12, boxShadow: 'var(--app-shadow)',
          flex: 1, display: 'flex', overflow: 'hidden',
        }}>
          {/* 左侧结果列表 */}
          <div style={{
            width: 360, flexShrink: 0,
            display: 'flex', flexDirection: 'column', padding: '12px 16px',
            overflow: 'auto', borderRight: '1px solid var(--app-border)',
          }}>
            <Spin spinning={isLoading}>
              <Table
                dataSource={results}
                columns={columns}
                rowKey={(r) => r.stock_code + r.match_time}
                pagination={{
                  current: page, pageSize, total: total || 0,
                  showTotal: (t) => `共 ${t} 条`,
                  onChange: (p) => setPage(p),
                  size: 'small',
                }}
                size="small"
                showHeader={false}
                onRow={(r) => ({
                  onClick: () => setSelectedStock(r.stock_code),
                  style: { cursor: 'pointer', background: selectedStock === r.stock_code ? '#f5f5ff' : undefined, transition: 'background 0.15s' },
                })}
              />
            </Spin>
          </div>

          {/* 右侧 iframe */}
          {selectedStock && (
            <div style={{ flex: 1, display: 'flex', flexDirection: 'column', overflow: 'hidden' }}>
              <IframeViewer
                stockCode={selectedStock}
                platform={platform}
              />
            </div>
          )}
        </div>
      )}
    </div>
  )
}
