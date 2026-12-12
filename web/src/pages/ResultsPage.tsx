import React, { useState } from 'react'
import { Typography, Table, Button, Tag, Spin, Select, Space, message } from 'antd'
import { StarOutlined } from '@ant-design/icons'
import { useQuery, useMutation } from '@tanstack/react-query'
import { fetchTaskResults } from '../api/tasks'
import { fetchTasksAll } from '../api/tasks'
import { addWatchlist } from '../api/watchlist'
import IframeViewer from '../components/IframeViewer'
import type { TaskResult, Platform } from '../types'

const { Title } = Typography

export default function ResultsPage() {
  const [selectedStock, setSelectedStock] = useState<string | null>(null)
  const platform: Platform = 'tonghuashun'
  const [selectedTaskId, setSelectedTaskId] = useState<number | undefined>()
  const [addingStock, setAddingStock] = useState<string | null>(null)

  const { data: tasks } = useQuery({ queryKey: ['tasks-all'], queryFn: fetchTasksAll })

  const { data, isLoading } = useQuery({
    queryKey: ['results', selectedTaskId],
    queryFn: async (): Promise<{ results: TaskResult[]; total: number }> => {
      if (selectedTaskId) {
        const detail = await fetchTaskResults(selectedTaskId, 1, 500)
        return { results: detail.results, total: detail.total_results }
      }
      return { results: [], total: 0 }
    },
  })

  const results: TaskResult[] = data?.results || []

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
    { title: '股票代码', dataIndex: 'stock_code', width: 90 },
    { title: '股票名称', dataIndex: 'stock_name', width: 100 },
    { title: '策略', dataIndex: 'strategy_name', width: 80 },
    { title: '计算结果', dataIndex: 'calculation_result', ellipsis: true },
    {
      title: '匹配度', dataIndex: 'score', width: 70,
      render: (v: number) => <Tag color={v >= 0.8 ? 'success' : v >= 0.6 ? 'warning' : 'default'}>{v.toFixed(2)}</Tag>,
    },
    { title: '匹配时间', dataIndex: 'match_time', width: 140 },
    {
      title: '操作', width: 140,
      render: (_: any, r: TaskResult) => (
        <Space>
          <Button type="primary" size="small" onClick={() => setSelectedStock(selectedStock === r.stock_code ? null : r.stock_code)}>
            详情
          </Button>
<Button size="small" icon={<StarOutlined />} loading={addingStock === r.stock_code}
             onClick={(e) => {
               e.stopPropagation()
               setAddingStock(r.stock_code)
               addMut.mutate({ stock_code: r.stock_code, full_code: r.full_code || '', stock_name: r.stock_name })
             }}>
             自选
           </Button>
        </Space>
      ),
    },
  ]

  if (isLoading) return <Spin size="large" style={{ display: 'block', marginTop: 120 }} />

  return (
    <div style={{ height: '100%', display: 'flex', flexDirection: 'column' }}>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 16, flexShrink: 0 }}>
        <Title level={4} style={{ margin: 0 }}>选股结果</Title>
        <Space>
          <span style={{ color: 'var(--app-muted)' }}>按任务筛选：</span>
          <Select
            allowClear
            placeholder="全部任务"
            style={{ width: 200 }}
            value={selectedTaskId}
            onChange={(id) => { setSelectedTaskId(id); setSelectedStock(null) }}
            options={tasks?.map((t) => ({ label: `${t.name} (#${t.id})`, value: t.id }))}
          />
        </Space>
      </div>

      <div style={{
        background: 'var(--app-surface)', borderRadius: 12, boxShadow: 'var(--app-shadow)',
        flex: 1, display: 'flex', overflow: 'hidden',
      }}>
        <div style={{
          width: selectedStock ? 380 : '100%', flexShrink: 0,
          display: 'flex', flexDirection: 'column', padding: 16,
          overflow: 'auto', borderRight: selectedStock ? '1px solid var(--app-border)' : 'none',
        }}>
          <Table
            dataSource={results}
            columns={columns}
            rowKey={(r) => `${r.stock_code}_${r.match_time}`}
            pagination={{ pageSize: 20, showSizeChanger: true, showTotal: (t) => `共 ${t} 条` }}
            size="middle"
            onRow={(r) => ({
              onClick: () => setSelectedStock(selectedStock === r.stock_code ? null : r.stock_code),
              style: { cursor: 'pointer', background: selectedStock === r.stock_code ? '#f5f5ff' : undefined },
            })}
          />
        </div>
        {selectedStock && (
          <div style={{ flex: 1, display: 'flex', flexDirection: 'column', overflow: 'hidden' }}>
            <IframeViewer
              stockCode={selectedStock}
              platform={platform}
            />
          </div>
        )}
      </div>
    </div>
  )
}
