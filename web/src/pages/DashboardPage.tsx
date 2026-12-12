import { useQuery } from '@tanstack/react-query'
import { Table, Typography, Spin, Card, Tag } from 'antd'
import { useNavigate } from 'react-router-dom'
import { listAccounts } from '../api/sim-trading'
import { fetchTasks } from '../api/tasks'
import {
  LineChart, Line, XAxis, YAxis, CartesianGrid, Tooltip,
  ResponsiveContainer, Area, AreaChart,
} from 'recharts'
import { fetchPositionStats, fetchProfitTrend, fetchPositionList } from '../api/positions'
import StatCard from '../components/StatCard'
import type { Position } from '../types'

const { Title } = Typography

export default function DashboardPage() {
  const navigate = useNavigate()

  const { data: positionStats } = useQuery({ queryKey: ['position-stats'], queryFn: fetchPositionStats })
  const { data: profitTrend, isLoading: loadingTrend } = useQuery({ queryKey: ['profit-trend'], queryFn: fetchProfitTrend })
  const { data: holdingResp, isLoading: loadingHoldings } = useQuery({
    queryKey: ['positions', 'holding'],
    queryFn: () => fetchPositionList('holding'),
  })

  const { data: accountsData } = useQuery({
    queryKey: ['sim-accounts'],
    queryFn: listAccounts,
  })
  const accounts = accountsData?.items || []

  const { data: tasksData } = useQuery({
    queryKey: ['tasks'],
    queryFn: () => fetchTasks(1, 10),
  })
  const tasks = tasksData?.items || []

  const winRatePct = positionStats ? (positionStats.win_rate * 100).toFixed(1) : '0.0'
  const totalProfit = positionStats?.total_profit ?? 0
  const profitSign = totalProfit >= 0 ? '+' : ''

  const holdingColumns = [
    { title: '股票代码', dataIndex: 'stock_code', width: 100 },
    { title: '名称', dataIndex: 'stock_name', width: 120 },
    { title: '持仓数量', dataIndex: 'shares', width: 90, render: (v: number) => v.toLocaleString() },
    {
      title: '成本价', dataIndex: 'cost_price', width: 100,
      render: (v: number) => v.toFixed(2),
    },
    {
      title: '止损价', dataIndex: 'stop_price', width: 100,
      render: (v: number) => v.toFixed(2),
    },
  ]

  const loading = loadingTrend || loadingHoldings

  if (loading) {
    return <Spin size="large" style={{ display: 'block', marginTop: 120 }} />
  }

  const cumulativeData = profitTrend ?? []
  const holdings = (holdingResp?.items ?? []) as Position[]

  // Custom tooltip for the chart
  const ChartTooltip = ({ active, payload, label }: any) => {
    if (active && payload && payload.length) {
      return (
        <div style={{ background: 'var(--app-surface)', padding: '8px 12px', border: '1px solid var(--app-border)', borderRadius: 6, boxShadow: 'var(--app-shadow)' }}>
          <div style={{ fontSize: 12, color: 'var(--app-muted)' }}>{label}</div>
          <div style={{ fontSize: 14, fontWeight: 600, color: payload[0].payload.cumulative_profit >= 0 ? '#52c41a' : '#f5222d' }}>
            {payload[0].payload.cumulative_profit >= 0 ? '+' : ''}{payload[0].payload.cumulative_profit.toFixed(2)}
          </div>
        </div>
      )
    }
    return null
  }

  return (
    <div>
      <Title level={4} style={{ marginBottom: 20 }}>首页概览</Title>

      {/* Stat Cards */}
      <div style={{ display: 'grid', gridTemplateColumns: 'repeat(4, 1fr)', gap: 16, marginBottom: 24 }}>
        <StatCard title="胜率" value={`${winRatePct}%`} color="#43e97b" />
        <StatCard title="累计盈利" value={`${profitSign}${totalProfit.toFixed(2)}`} color="#f093fb" />
        <StatCard title="当前持仓" value={positionStats?.holding_count ?? 0} color="#4facfe" />
        <StatCard title="已完成交易" value={positionStats?.total_trades ?? 0} color="#667eea" />
      </div>

      {/* Two-column layout: chart + holdings */}
      <div style={{ display: 'flex', gap: 24 }}>
        {/* Left: Profit Trend Chart */}
        <div style={{ flex: 1, minWidth: 0 }}>
          <Card title="收益走势" style={{ borderRadius: 12, boxShadow: 'var(--app-shadow)' }}>
            {cumulativeData.length > 0 ? (
              <ResponsiveContainer width="100%" height={360}>
                <AreaChart data={cumulativeData} margin={{ top: 10, right: 20, left: 0, bottom: 0 }}>
                  <defs>
                    <linearGradient id="profitGradient" x1="0" y1="0" x2="0" y2="1">
                      <stop offset="5%" stopColor="#52c41a" stopOpacity={0.3} />
                      <stop offset="95%" stopColor="#52c41a" stopOpacity={0.02} />
                    </linearGradient>
                  </defs>
                  <CartesianGrid strokeDasharray="3 3" stroke="var(--app-border)" />
                  <XAxis
                    dataKey="date"
                    tick={{ fontSize: 12, fill: '#999' }}
                    axisLine={{ stroke: 'var(--app-border)' }}
                    tickLine={false}
                  />
                  <YAxis
                    tick={{ fontSize: 12, fill: '#999' }}
                    axisLine={{ stroke: 'var(--app-border)' }}
                    tickLine={false}
                    tickFormatter={(v: number) => v.toFixed(0)}
                  />
                  <Tooltip content={<ChartTooltip />} />
                  <Area
                    type="monotone"
                    dataKey="cumulative_profit"
                    stroke="#52c41a"
                    strokeWidth={2}
                    fill="url(#profitGradient)"
                    dot={false}
                    activeDot={{ r: 5, fill: '#52c41a', stroke: '#fff', strokeWidth: 2 }}
                  />
                </AreaChart>
              </ResponsiveContainer>
            ) : (
              <div style={{ textAlign: 'center', padding: '80px 0', color: 'var(--app-muted)' }}>
                暂无已完成的交易记录
              </div>
            )}
          </Card>
        </div>

        {/* Right: Current Holdings */}
        <div style={{ flex: 1, minWidth: 0 }}>
          <Card title="当前持仓" style={{ borderRadius: 12, boxShadow: 'var(--app-shadow)' }}>
            {holdings.length > 0 ? (
              <Table
                dataSource={holdings}
                columns={holdingColumns}
                rowKey="id"
                pagination={false}
                size="middle"
                onRow={(record) => ({
                  onClick: () => navigate(`/positions?id=${record.id}`),
                  style: { cursor: 'pointer' },
                })}
              />
            ) : (
              <div style={{ textAlign: 'center', padding: '80px 0', color: 'var(--app-muted)' }}>
                暂无持仓记录
              </div>
            )}
          </Card>
        </div>
      </div>

      {/* 模拟账户概览 */}
      <Card title="模拟账户概览" style={{ marginTop: 24, borderRadius: 12, boxShadow: 'var(--app-shadow)' }}>
        <Table
          dataSource={accounts}
          columns={[
            { title: '账户名称', dataIndex: 'name', key: 'name' },
            {
              title: '状态', dataIndex: 'status', key: 'status',
              render: (v: string) => {
                const m: Record<string, { color: string; text: string }> = {
                  running: { color: 'green', text: '运行中' },
                  paused: { color: 'orange', text: '已暂停' },
                  stopped: { color: 'default', text: '已停止' },
                }
                const cfg = m[v] || { color: 'default', text: v }
                return <Tag color={cfg.color}>{cfg.text}</Tag>
              },
            },
            { title: '创建时间', dataIndex: 'created_at', key: 'created_at' },
            {
              title: '操作', key: 'action',
              render: (_: any, record: any) => (
                <a onClick={() => navigate(`/sim/${record.id}`)}>查看详情</a>
              ),
            },
          ]}
          rowKey="id"
          size="small"
          pagination={false}
          locale={{ emptyText: '暂无模拟账户' }}
        />
      </Card>

      {/* 任务执行记录 */}
      <Card title="任务执行记录" style={{ marginTop: 16, borderRadius: 12, boxShadow: 'var(--app-shadow)' }}>
        <Table
          dataSource={tasks}
          columns={[
            { title: '任务名称', dataIndex: 'name', key: 'name' },
            { title: '策略', dataIndex: 'strategy_name', key: 'strategy_name', render: (v: string) => v || '-' },
            {
              title: '状态', dataIndex: 'status', key: 'status',
              render: (v: string) => {
                const m: Record<string, { color: string; text: string }> = {
                  success: { color: 'green', text: '成功' },
                  running: { color: 'blue', text: '运行中' },
                  failed: { color: 'red', text: '失败' },
                }
                const cfg = m[v] || { color: 'default', text: v }
                return <Tag color={cfg.color}>{cfg.text}</Tag>
              },
            },
            { title: '上次执行', dataIndex: 'last_executed_at', key: 'last_executed_at', render: (v: string) => v || '-' },
            { title: '结果数', dataIndex: 'result_count', key: 'result_count', render: (v: number) => v ?? '-' },
          ]}
          rowKey="id"
          size="small"
          pagination={false}
          locale={{ emptyText: '暂无任务记录' }}
        />
      </Card>
    </div>
  )
}
