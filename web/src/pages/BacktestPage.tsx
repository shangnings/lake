import React, { useState } from 'react'
import { Typography, Table, Button, Space, Tag, Modal, Form, Select, DatePicker, InputNumber, message, Spin, Card, Row, Col, Statistic, Descriptions } from 'antd'
import { PlusOutlined, ReloadOutlined, BarChartOutlined } from '@ant-design/icons'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import client from '../api/client'
import type { Dayjs } from 'dayjs'

const { Title } = Typography
const { RangePicker } = DatePicker

interface BacktestTask {
  id: number
  name: string
  strategy_id: string
  start_date: string
  end_date: string
  status: string
  total_signals: number
  win_count: number
  lose_count: number
  win_rate: number
  avg_return: number
  total_return: number
  max_drawdown: number
  error_message?: string
  created_at: string
  completed_at?: string
}

interface BacktestSignal {
  id: number
  task_id: number
  signal_date: string
  stock_code: string
  score: number
  entry_price: number
  exit_price: number
  return_pct: number
  is_win: boolean
}

const strategyOptions = [
  { value: 'momentum', label: '趋势策略' },
  { value: 'breakout', label: '突破策略' },
  { value: 'reversal', label: '反转策略' },
  { value: 'shadow_line', label: '长下影线' },
  { value: 'golden_needle', label: '金针探底' },
  { value: 'macd_divergence', label: 'MACD底背离' },
  { value: 'simple_volume_spike', label: '放量检测' },
]

const statusMap: Record<string, { color: string; text: string }> = {
  pending: { color: 'default', text: '等待中' },
  running: { color: 'processing', text: '运行中' },
  success: { color: 'success', text: '已完成' },
  failed: { color: 'error', text: '失败' },
}

function fetchTasks(): Promise<{ total: number; items: BacktestTask[] }> {
  return client.get('/backtest/tasks')
}

function createTask(data: {
  name: string
  strategy_id: string
  start_date: string
  end_date: string
  forward_days: number
  max_klines: number
  max_signals: number
}): Promise<BacktestTask> {
  return client.post('/backtest/tasks', data)
}

function deleteTask(id: number): Promise<void> {
  return client.delete(`/backtest/tasks/${id}`)
}

function fetchTaskDetail(id: number): Promise<{ task: BacktestTask; signals: BacktestSignal[] }> {
  return client.get(`/backtest/tasks/${id}`)
}

export default function BacktestPage() {
  const queryClient = useQueryClient()
  const [createModalOpen, setCreateModalOpen] = useState(false)
  const [detailModalOpen, setDetailModalOpen] = useState(false)
  const [selectedTaskId, setSelectedTaskId] = useState<number | null>(null)
  const [form] = Form.useForm()

  const { data, isLoading } = useQuery({ queryKey: ['backtestTasks'], queryFn: fetchTasks })

  const createMut = useMutation({
    mutationFn: createTask,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['backtestTasks'] })
      message.success('回测任务创建成功')
      setCreateModalOpen(false)
    },
    onError: (err: Error) => message.error(err.message),
  })

  const deleteMut = useMutation({
    mutationFn: deleteTask,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['backtestTasks'] })
      message.success('删除成功')
      if (selectedTaskId) {
        setDetailModalOpen(false)
        setSelectedTaskId(null)
      }
    },
    onError: (err: Error) => message.error(err.message),
  })

  const { data: detailData, isFetching: detailLoading } = useQuery({
    queryKey: ['backtestTaskDetail', selectedTaskId],
    queryFn: () => fetchTaskDetail(selectedTaskId!),
    enabled: !!selectedTaskId && detailModalOpen,
  })

  const openCreate = () => {
    form.resetFields()
    setCreateModalOpen(true)
  }

  const handleCreate = async () => {
    const values = await form.validateFields()
    const [startDate, endDate] = values.dateRange
    createMut.mutate({
      name: values.name || '',
      strategy_id: values.strategy_id,
      start_date: startDate.format('YYYY-MM-DD'),
      end_date: endDate.format('YYYY-MM-DD'),
      forward_days: values.forward_days || 5,
      max_klines: values.max_klines || 200,
      max_signals: values.max_signals || 0,
    })
  }

  const showDetail = (id: number) => {
    setSelectedTaskId(id)
    setDetailModalOpen(true)
  }

  const handleDelete = (id: number, e?: React.MouseEvent) => {
    e?.stopPropagation()
    Modal.confirm({
      title: '确认删除',
      content: '确定要删除该回测任务及其信号数据吗？',
      onOk: () => deleteMut.mutate(id),
    })
  }

  const statusValue = (task: BacktestTask) => {
    const s = statusMap[task.status] || { color: 'default', text: task.status }
    return <Tag color={s.color}>{s.text}</Tag>
  }

  const columns = [
    { title: '名称', dataIndex: 'name', ellipsis: true },
    {
      title: '策略',
      dataIndex: 'strategy_id',
      width: 100,
      render: (v: string) => {
        const opt = strategyOptions.find((o) => o.value === v)
        return opt?.label || v
      },
    },
    { title: '开始日期', dataIndex: 'start_date', width: 100 },
    { title: '结束日期', dataIndex: 'end_date', width: 100 },
    { title: '状态', dataIndex: 'status', width: 80, render: (_: string, r: BacktestTask) => statusValue(r) },
    { title: '信号数', dataIndex: 'total_signals', width: 70 },
    {
      title: '胜率',
      dataIndex: 'win_rate',
      width: 70,
      render: (v: number) => (v ? v.toFixed(1) + '%' : '-'),
    },
    {
      title: '总收益',
      dataIndex: 'total_return',
      width: 80,
      render: (v: number) =>
        v != null ? <span style={{ color: v >= 0 ? '#52c41a' : '#ff4d4f' }}>{v.toFixed(2)}%</span> : '-',
    },
    {
      title: '操作',
      width: 120,
      render: (_: any, r: BacktestTask) => (
        <Space>
          <Button type="link" size="small" icon={<BarChartOutlined />} onClick={() => showDetail(r.id)}>
            详情
          </Button>
          <Button type="link" size="small" danger onClick={(e) => handleDelete(r.id, e)}>
            删除
          </Button>
        </Space>
      ),
    },
  ]

  if (isLoading) return <Spin size="large" style={{ display: 'block', marginTop: 120 }} />

  return (
    <div>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 20 }}>
        <Title level={4} style={{ margin: 0 }}>
          回测系统
        </Title>
        <Space>
          <Button icon={<ReloadOutlined />} onClick={() => queryClient.invalidateQueries({ queryKey: ['backtestTasks'] })}>
            刷新
          </Button>
          <Button type="primary" icon={<PlusOutlined />} onClick={openCreate}>
            新建回测
          </Button>
        </Space>
      </div>

      <div style={{ background: 'var(--app-surface)', borderRadius: 12, padding: 24, boxShadow: 'var(--app-shadow)' }}>
        <Table
          dataSource={data?.items}
          columns={columns}
          rowKey="id"
          pagination={{ pageSize: 20, showSizeChanger: true, showTotal: (t: number) => `共 ${t} 条` }}
          size="middle"
          onRow={(record) => ({
            onClick: () => showDetail(record.id),
            style: { cursor: 'pointer' },
          })}
        />
      </div>

      {/* 新建回测 Modal */}
      <Modal
        title="新建回测"
        open={createModalOpen}
        onCancel={() => setCreateModalOpen(false)}
        onOk={handleCreate}
        okText="开始回测"
        cancelText="取消"
        destroyOnClose
        confirmLoading={createMut.isPending}
        width={560}
      >
        <Form form={form} layout="vertical" style={{ marginTop: 16 }}>
          <Form.Item name="name" label="任务名称">
            <Select
              mode="tags"
              maxCount={1}
              placeholder="可选，留空自动生成"
              options={[]}
              onChange={(v) => form.setFieldValue('name', v[0] || '')}
              style={{ width: '100%' }}
            />
          </Form.Item>
          <Form.Item name="strategy_id" label="策略" rules={[{ required: true, message: '请选择策略' }]}>
            <Select placeholder="选择回测策略" options={strategyOptions} />
          </Form.Item>
          <Form.Item name="dateRange" label="回测日期范围" rules={[{ required: true, message: '请选择日期范围' }]}>
            <RangePicker style={{ width: '100%' }} />
          </Form.Item>
          <Row gutter={16}>
            <Col span={8}>
              <Form.Item name="forward_days" label="持有天数" initialValue={5}>
                <InputNumber min={1} max={60} style={{ width: '100%' }} />
              </Form.Item>
            </Col>
            <Col span={8}>
              <Form.Item name="max_klines" label="最大K线数" initialValue={200}>
                <InputNumber min={50} max={1000} style={{ width: '100%' }} />
              </Form.Item>
            </Col>
            <Col span={8}>
              <Form.Item name="max_signals" label="最大信号数" initialValue={0}>
                <InputNumber min={0} max={10000} style={{ width: '100%' }} />
              </Form.Item>
            </Col>
          </Row>
        </Form>
      </Modal>

      {/* 详情 Modal */}
      <Modal
        title="回测详情"
        open={detailModalOpen}
        onCancel={() => {
          setDetailModalOpen(false)
          setSelectedTaskId(null)
        }}
        footer={[
          <Button key="delete" danger onClick={() => selectedTaskId && handleDelete(selectedTaskId)}>
            删除此任务
          </Button>,
          <Button key="close" onClick={() => { setDetailModalOpen(false); setSelectedTaskId(null) }}>
            关闭
          </Button>,
        ]}
        width={900}
        destroyOnClose
      >
        {detailLoading ? (
          <Spin style={{ display: 'block', marginTop: 60 }} />
        ) : detailData ? (
          <>
            {/* 统计卡片 */}
            <Row gutter={[16, 16]} style={{ marginBottom: 24 }}>
              <Col span={6}>
                <Card size="small">
                  <Statistic title="信号总数" value={detailData.task.total_signals} />
                </Card>
              </Col>
              <Col span={6}>
                <Card size="small">
                  <Statistic title="胜率" value={detailData.task.win_rate} suffix="%" precision={1} />
                </Card>
              </Col>
              <Col span={6}>
                <Card size="small">
                  <Statistic
                    title="总收益"
                    value={detailData.task.total_return}
                    precision={2}
                    suffix="%"
                    valueStyle={{ color: (detailData.task.total_return || 0) >= 0 ? '#52c41a' : '#ff4d4f' }}
                  />
                </Card>
              </Col>
              <Col span={6}>
                <Card size="small">
                  <Statistic title="最大回撤" value={detailData.task.max_drawdown} precision={2} suffix="%" />
                </Card>
              </Col>
            </Row>

            {/* 任务信息 */}
            <Descriptions size="small" column={4} bordered style={{ marginBottom: 24 }}>
              <Descriptions.Item label="策略">
                {strategyOptions.find((o) => o.value === detailData.task.strategy_id)?.label ||
                  detailData.task.strategy_id}
              </Descriptions.Item>
              <Descriptions.Item label="开始日期">{detailData.task.start_date}</Descriptions.Item>
              <Descriptions.Item label="结束日期">{detailData.task.end_date}</Descriptions.Item>
              <Descriptions.Item label="状态">{statusValue(detailData.task)}</Descriptions.Item>
              <Descriptions.Item label="获胜">{detailData.task.win_count}</Descriptions.Item>
              <Descriptions.Item label="失败">{detailData.task.lose_count}</Descriptions.Item>
              <Descriptions.Item label="平均收益" span={2}>
                {detailData.task.avg_return?.toFixed(2)}%
              </Descriptions.Item>
            </Descriptions>

            {/* 信号详情表 */}
            <Typography.Text strong style={{ display: 'block', marginBottom: 12 }}>
              信号详情 ({detailData.signals.length} 条)
            </Typography.Text>
            <Table
              dataSource={detailData.signals}
              columns={[
                { title: '日期', dataIndex: 'signal_date', width: 100 },
                { title: '股票代码', dataIndex: 'stock_code', width: 100 },
                {
                  title: '评分',
                  dataIndex: 'score',
                  width: 70,
                  render: (v: number) => v?.toFixed(4),
                },
                {
                  title: '入场价',
                  dataIndex: 'entry_price',
                  width: 90,
                  render: (v: number) => v?.toFixed(2),
                },
                {
                  title: '出场价',
                  dataIndex: 'exit_price',
                  width: 90,
                  render: (v: number) => v?.toFixed(2),
                },
                {
                  title: '收益率',
                  dataIndex: 'return_pct',
                  width: 80,
                  render: (v: number) => (
                    <span style={{ color: v >= 0 ? '#52c41a' : '#ff4d4f' }}>
                      {v?.toFixed(2)}%
                    </span>
                  ),
                },
                {
                  title: '结果',
                  dataIndex: 'is_win',
                  width: 60,
                  render: (v: boolean) => <Tag color={v ? 'success' : 'error'}>{v ? '赢' : '输'}</Tag>,
                },
              ]}
              rowKey="id"
              size="small"
              pagination={{ pageSize: 30, showSizeChanger: true }}
            />
          </>
        ) : null}
      </Modal>
    </div>
  )
}
