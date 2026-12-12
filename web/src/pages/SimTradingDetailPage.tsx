import React, { useState } from 'react'
import { useParams, useNavigate } from 'react-router-dom'
import { useQuery } from '@tanstack/react-query'
import { Card, Table, Tabs, Tag, Row, Col, Button, Space, Descriptions, Statistic, Spin, message } from 'antd'
import { ArrowLeftOutlined, PauseCircleOutlined, PlayCircleOutlined } from '@ant-design/icons'
import { AreaChart, Area, XAxis, YAxis, Tooltip, ResponsiveContainer, BarChart, Bar, Cell, Line, Legend } from 'recharts'
import { fetchAccountDetail, listOrders, listTrades, fetchPerformance } from '../api/sim-trading'
import type { SimOrder } from '../types'
import StatCard from '../components/StatCard'

export default function SimTradingDetailPage() {
  const { id } = useParams<{ id: string }>()
  const navigate = useNavigate()
  const accountId = Number(id)

  const { data: detail, isLoading: detailLoading } = useQuery({
    queryKey: ['account-detail', accountId],
    queryFn: () => fetchAccountDetail(accountId),
    enabled: !!accountId,
  })

  const { data: ordersData, isLoading: ordersLoading } = useQuery({
    queryKey: ['account-orders', accountId],
    queryFn: () => listOrders({ account_id: accountId }),
    enabled: !!accountId,
  })

  const orders = (ordersData as any)?.items || []

  // 绩效统计
  const { data: perf } = useQuery({
    queryKey: ['sim-performance', accountId],
    queryFn: () => fetchPerformance(accountId),
    enabled: !!accountId,
  })

  const performanceTab = () => {
    if (!perf) return <Spin style={{ display: 'block', margin: '40px auto' }} />
    return (
      <>
        {/* 指标卡片 */}
        <div style={{ display: 'grid', gridTemplateColumns: 'repeat(4, 1fr)', gap: 12, marginBottom: 16 }}>
          <StatCard title="总交易" value={perf.total_trades} color="#667eea" />
          <StatCard title="胜率" value={`${perf.win_rate}%`} color={perf.win_rate >= 50 ? '#52c41a' : '#ff4d4f'} />
          <StatCard title="累计盈亏" value={`¥${perf.total_profit.toFixed(2)}`} color={perf.total_profit >= 0 ? '#52c41a' : '#ff4d4f'} />
          <StatCard title="最大回撤" value={`${perf.max_drawdown}%`} color="#faad14" />
        </div>
        <div style={{ display: 'grid', gridTemplateColumns: 'repeat(4, 1fr)', gap: 12, marginBottom: 24 }}>
          <StatCard title="平均盈亏" value={`¥${perf.avg_profit.toFixed(2)}`} color="#4facfe" />
          <StatCard title="平均盈利" value={`¥${perf.avg_win.toFixed(2)}`} color="#52c41a" />
          <StatCard title="平均亏损" value={`¥${perf.avg_loss.toFixed(2)}`} color="#ff4d4f" />
          <StatCard title="盈亏比" value={perf.profit_factor.toFixed(2)} color="#722ed1" />
        </div>
        <div style={{ display: 'grid', gridTemplateColumns: 'repeat(3, 1fr)', gap: 12, marginBottom: 24 }}>
          <StatCard title="夏普比率" value={perf.sharpe_ratio.toFixed(2)} color={perf.sharpe_ratio >= 1 ? '#52c41a' : perf.sharpe_ratio >= 0 ? '#faad14' : '#ff4d4f'} />
          <StatCard title="索提诺比率" value={perf.sortino_ratio.toFixed(2)} color={perf.sortino_ratio >= 1 ? '#52c41a' : perf.sortino_ratio >= 0 ? '#faad14' : '#ff4d4f'} />
          <StatCard title="Calmar比率" value={perf.calmar_ratio.toFixed(2)} color={perf.calmar_ratio >= 1 ? '#52c41a' : perf.calmar_ratio >= 0 ? '#faad14' : '#ff4d4f'} />
        </div>

        {/* 收益率曲线 */}
        <Card title="累计收益曲线" size="small" style={{ marginBottom: 16 }}>
          {perf.profit_curve.length > 0 ? (
            <ResponsiveContainer width="100%" height={250}>
              <AreaChart data={perf.profit_curve}>
                <XAxis dataKey="date" />
                <YAxis />
                <Tooltip />
                <Area type="monotone" dataKey="cumulative" stroke="#52c41a" fill="#52c41a" fillOpacity={0.1} />
              </AreaChart>
            </ResponsiveContainer>
          ) : <div style={{ textAlign: 'center', color: 'var(--app-muted)', padding: 40 }}>暂无数据</div>}
        </Card>

        {/* 月度统计 */}
        <Card title="月度统计" size="small" style={{ marginBottom: 16 }}>
          {perf.monthly_stats && perf.monthly_stats.length > 0 ? (
            <ResponsiveContainer width="100%" height={250}>
              <BarChart data={perf.monthly_stats}>
                <XAxis dataKey="month" />
                <YAxis yAxisId="left" />
                <YAxis yAxisId="right" orientation="right" />
                <Tooltip
                  formatter={(value: any, name: any) => {
                    const labels: Record<string, string> = {
                      profit: '盈亏',
                      win_rate: '胜率',
                    }
                    return [name === 'win_rate' ? `${value}%` : `¥${value.toFixed(2)}`, labels[name] || name]
                  }}
                />
                <Bar yAxisId="left" dataKey="profit" name="profit" radius={[4, 4, 0, 0]}>
                  {perf.monthly_stats.map((entry: any, idx: number) => (
                    <Cell key={idx} fill={entry.profit >= 0 ? '#52c41a' : '#ff4d4f'} />
                  ))}
                </Bar>
                <Line yAxisId="right" type="monotone" dataKey="win_rate" name="win_rate" stroke="#722ed1" strokeWidth={2} dot={{ r: 3 }} />
                <Legend />
              </BarChart>
            </ResponsiveContainer>
          ) : <div style={{ textAlign: 'center', color: 'var(--app-muted)', padding: 40 }}>暂无月度数据</div>}
        </Card>
      </>
    )
  }

  const account = detail?.account
  const statusColor = account?.status === 'running' ? 'green' : account?.status === 'paused' ? 'orange' : 'default'
  const statusText = account?.status === 'running' ? '运行中' : account?.status === 'paused' ? '已暂停' : '已停止'

  // Tab1: 账户总览
  const tabOverview = (
    <div>
      {detailLoading ? (
        <Spin style={{ display: 'block', margin: '40px auto' }} />
      ) : detail ? (
        <>
          <Row gutter={[16, 16]} style={{ marginBottom: 24 }}>
            <Col xs={12} sm={6}>
              <Card>
                <Statistic title="总资产" prefix="¥" value={detail.total_asset} precision={2} />
              </Card>
            </Col>
            <Col xs={12} sm={6}>
              <Card>
                <Statistic title="可用现金" prefix="¥" value={detail.account.cash} precision={2} />
              </Card>
            </Col>
            <Col xs={12} sm={6}>
              <Card>
                <Statistic
                  title="累计盈亏"
                  prefix="¥"
                  value={detail.total_profit}
                  precision={2}
                  valueStyle={{ color: detail.total_profit >= 0 ? '#3f8600' : '#cf1322' }}
                />
              </Card>
            </Col>
            <Col xs={12} sm={6}>
              <Card>
                <Statistic title="胜率" value={detail.win_rate} suffix="%" precision={2} />
              </Card>
            </Col>
          </Row>

          <Row gutter={[16, 16]} style={{ marginBottom: 24 }}>
            <Col xs={12} sm={6}>
              <Card>
                <Statistic title="持仓市值" prefix="¥" value={detail.position_value} precision={2} />
              </Card>
            </Col>
            <Col xs={12} sm={6}>
              <Card>
                <Statistic title="交易次数" value={detail.total_trades} />
              </Card>
            </Col>
            <Col xs={12} sm={6}>
              <Card>
                <Statistic title="平均收益率" prefix="¥" value={detail.avg_return} precision={2} />
              </Card>
            </Col>
          </Row>

          {/* 关联任务 */}
          {detail.task && (
            <Card title="关联任务" size="small" style={{ marginBottom: 24 }}>
              <Descriptions column={3} size="small">
                <Descriptions.Item label="任务名称">{detail.task.name}</Descriptions.Item>
                <Descriptions.Item label="策略ID">{detail.task.strategy_id}</Descriptions.Item>
                <Descriptions.Item label="状态">
                  <Tag color={detail.task.status === 'success' ? 'green' : detail.task.status === 'running' ? 'blue' : 'default'}>
                    {detail.task.status}
                  </Tag>
                </Descriptions.Item>
                <Descriptions.Item label="K线周期">{({ "1min": "1分钟", "5min": "5分钟", "30min": "30分钟", day: "1天", week: "1周", month: "1月" } as Record<string, string>)[detail.task.kline_level || detail.task.period_type] || "1天"}</Descriptions.Item>
                <Descriptions.Item label="交易所过滤">{detail.task.exchange_filter || '-'}</Descriptions.Item>
                <Descriptions.Item label="启用">
                  {detail.task.is_enabled ? <Tag color="green">是</Tag> : <Tag color="red">否</Tag>}
                </Descriptions.Item>
              </Descriptions>
            </Card>
          )}

          {/* 当前持仓 */}
          <Card title={`当前持仓（${detail.holdings?.length || 0}只）`} size="small">
            <Table
              dataSource={detail.holdings || []}
              columns={[
                { title: '股票代码', dataIndex: 'stock_code', key: 'stock_code', width: 100 },
                { title: '持仓数量', dataIndex: 'shares', key: 'shares', width: 90, render: (v: number) => v.toLocaleString() },
                { title: '成本均价', dataIndex: 'cost_price', key: 'cost_price', width: 90, render: (v: number) => `¥${v.toFixed(2)}` },
                { title: '现价', dataIndex: 'current_price', key: 'current_price', width: 90, render: (v: number) => `¥${v.toFixed(2)}` },
                { title: '市值', dataIndex: 'market_value', key: 'market_value', width: 100, render: (v: number) => `¥${v.toFixed(2)}` },
                { title: '盈亏%', dataIndex: 'profit_pct', key: 'profit_pct', width: 80, render: (v: number) => <span style={{ color: v >= 0 ? '#52c41a' : '#ff4d4f' }}>{v >= 0 ? '+' : ''}{v.toFixed(2)}%</span> },
              ]}
              rowKey="stock_code"
              size="small"
              pagination={false}
              locale={{ emptyText: '暂无持仓' }}
            />
          </Card>
        </>
      ) : (
        <p>账户不存在</p>
      )}
    </div>
  )

  // Tab2: 订单记录
  const tabOrders = (
    <Card title="订单记录" size="small">
      <Table
        dataSource={orders}
        columns={[
 { title: '股票代码', dataIndex: 'stock_code', key: 'stock_code', width: 100 },
          { title: '名称', dataIndex: 'stock_name', key: 'stock_name', width: 100 },
          {
            title: '方向', dataIndex: 'direction', key: 'direction', width: 60,
            render: (v: string) => <Tag color={v === 'buy' ? 'red' : 'green'}>{v === 'buy' ? '买入' : '卖出'}</Tag>,
          },
          {
            title: '类型', dataIndex: 'order_type', key: 'order_type', width: 70,
            render: (v: string) => ({ market: '市价', limit: '限价', stop: '止损' }[v] || v),
          },
          { title: '价格', dataIndex: 'price', key: 'price', width: 80, render: (v: number) => (v ? `¥${v.toFixed(2)}` : '-') },
          { title: '数量', dataIndex: 'quantity', key: 'quantity', width: 70 },
          { title: '成交', dataIndex: 'filled_qty', key: 'filled_qty', width: 60 },
          { title: '均价', dataIndex: 'avg_price', key: 'avg_price', width: 80, render: (v: number) => (v ? `¥${v.toFixed(2)}` : '-') },
          {
            title: '状态', dataIndex: 'status', key: 'status', width: 70,
            render: (v: string) => {
              const m: Record<string, { color: string; text: string }> = {
                pending: { color: 'blue', text: '待成交' },
                filled: { color: 'green', text: '已成交' },
                cancelled: { color: 'default', text: '已撤销' },
                partial: { color: 'orange', text: '部分成交' },
              }
              const cfg = m[v] || { color: 'default', text: v }
              return <Tag color={cfg.color}>{cfg.text}</Tag>
            },
          },
          { title: '时间', dataIndex: 'created_at', key: 'created_at', width: 160 },
        ]}
        rowKey="id"
        size="small"
        loading={ordersLoading}
        scroll={{ x: 1000 }}
        pagination={{ pageSize: 10, showSizeChanger: true }}
      />
    </Card>
  )

  // Tab3: 当前策略
  const tabStrategy = (
    <div>
      {detail ? (
        <>
          <Card title="策略信息" size="small" style={{ marginBottom: 16 }}>
            <Descriptions column={2} size="small">
              <Descriptions.Item label="策略ID">{detail.account.strategy_id || '未绑定'}</Descriptions.Item>
              <Descriptions.Item label="每信号金额">
                ¥{(detail.account.trade_amount || 10000).toLocaleString()}
              </Descriptions.Item>
              <Descriptions.Item label="取前N个信号">
                {detail.account.top_n ?? 3}
              </Descriptions.Item>
              <Descriptions.Item label="最小分数阈值">
                {detail.account.min_score ?? 0}
              </Descriptions.Item>
              <Descriptions.Item label="最大同时持仓">
                {detail.account.max_positions ?? 5}
              </Descriptions.Item>
              <Descriptions.Item label="单笔最大资金占比">
                {detail.account.max_per_position_pct ?? 20}%
              </Descriptions.Item>
              <Descriptions.Item label="板块分散">
                {detail.account.diversify_sectors ? <Tag color="green">是</Tag> : <Tag color="default">否</Tag>}
              </Descriptions.Item>
              <Descriptions.Item label="止损百分比">
                {detail.account.stop_percent ?? -5}%
              </Descriptions.Item>
              <Descriptions.Item label="止盈百分比">
                {detail.account.take_profit_percent ?? 10}%
              </Descriptions.Item>
              <Descriptions.Item label="智能定价">
                {detail.account.smart_pricing ? <Tag color="green">启用</Tag> : <Tag color="default">禁用</Tag>}
              </Descriptions.Item>
              <Descriptions.Item label="滑点优化">
                {detail.account.slippage_pct ?? 0.3}%
              </Descriptions.Item>
              <Descriptions.Item label="限价单超时">
                {detail.account.order_timeout_min ?? 5}分钟
              </Descriptions.Item>
              <Descriptions.Item label="运行状态">
                <Tag color={statusColor}>{statusText}</Tag>
              </Descriptions.Item>
            </Descriptions>
          </Card>

          {detail.task && (
            <Card title="关联任务详情" size="small" style={{ marginBottom: 16 }}>
              <Descriptions column={2} size="small">
                <Descriptions.Item label="任务名称">{detail.task.name}</Descriptions.Item>
                <Descriptions.Item label="执行器类型">{detail.task.executor_type}</Descriptions.Item>
                <Descriptions.Item label="策略ID">{detail.task.strategy_id}</Descriptions.Item>
                <Descriptions.Item label="股票范围">{detail.task.stock_scope || 'all'}</Descriptions.Item>
                <Descriptions.Item label="交易所过滤">{detail.task.exchange_filter || '-'}</Descriptions.Item>
                <Descriptions.Item label="K线周期">{({ "1min": "1分钟", "5min": "5分钟", "30min": "30分钟", day: "1天", week: "1周", month: "1月" } as Record<string, string>)[detail.task.kline_level || detail.task.period_type] || "1天"}</Descriptions.Item>
                <Descriptions.Item label="启用状态">
                  {detail.task.is_enabled ? <Tag color="green">已启用</Tag> : <Tag color="red">已禁用</Tag>}
                </Descriptions.Item>
                <Descriptions.Item label="任务状态">
                  <Tag color={detail.task.status === 'success' ? 'green' : detail.task.status === 'running' ? 'blue' : 'default'}>
                    {detail.task.status}
                  </Tag>
                </Descriptions.Item>
                {detail.task.last_executed_at && (
                  <Descriptions.Item label="上次执行">{detail.task.last_executed_at}</Descriptions.Item>
                )}
                {detail.task.next_executed_at && (
                  <Descriptions.Item label="下次执行">{detail.task.next_executed_at}</Descriptions.Item>
                )}
              </Descriptions>
            </Card>
          )}

          <Card title="操作" size="small">
            <Space>
              <Button icon={<PauseCircleOutlined />} disabled={account?.status !== 'running'}>
                暂停策略
              </Button>
              <Button icon={<PlayCircleOutlined />} disabled={account?.status !== 'paused'}>
                恢复策略
              </Button>
            </Space>
          </Card>
        </>
      ) : (
        <Spin style={{ display: 'block', margin: '40px auto' }} />
      )}
    </div>
  )

  return (
    <div>
      <div style={{ marginBottom: 16, display: 'flex', alignItems: 'center', gap: 12 }}>
        <Button icon={<ArrowLeftOutlined />} onClick={() => navigate('/sim')}>返回</Button>
        <h2 style={{ margin: 0 }}>
          账户详情：{account?.name || `#${accountId}`}
          {account && <Tag color={statusColor} style={{ marginLeft: 8 }}>{statusText}</Tag>}
        </h2>
      </div>

      <Tabs
        defaultActiveKey="overview"
        items={[
          { key: 'overview', label: '账户总览', children: tabOverview },
          { key: 'orders', label: '订单记录', children: tabOrders },
          { key: 'strategy', label: '当前策略', children: tabStrategy },
          { key: 'performance', label: '绩效统计', children: performanceTab() },
        ]}
      />
    </div>
  )
}
