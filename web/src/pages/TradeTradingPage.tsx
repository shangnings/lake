import React, { useState } from 'react'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { Card, Table, Button, Tag, Space, Switch, Modal, Form, Input, InputNumber, Select, Collapse, message, Divider } from 'antd'
import { PlusOutlined, EditOutlined, DeleteOutlined, EyeOutlined } from '@ant-design/icons'
import { useNavigate } from 'react-router-dom'
import { listAccounts, createAccount, updateAccount, deleteAccount, toggleAccount } from '../api/trade-trading'
import { fetchStrategies } from '../api/strategies'
import type { TradeAccount } from '../types'

const statusConfig: Record<string, { color: string; text: string }> = {
  running: { color: 'green', text: '运行中' },
  paused: { color: 'orange', text: '已暂停' },
  stopped: { color: 'default', text: '已停止' },
}

export default function TradeTradingPage() {
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const [createModalOpen, setCreateModalOpen] = useState(false)
  const [createForm] = Form.useForm()
  const [togglingId, setTogglingId] = useState<number | null>(null)
  const [editingAccount, setEditingAccount] = useState<TradeAccount | null>(null)

  const { data: accountsData, isLoading } = useQuery({
    queryKey: ['trade-accounts'],
    queryFn: listAccounts,
  })

  const { data: strategiesData } = useQuery({
    queryKey: ['strategies'],
    queryFn: fetchStrategies,
  })

  const createMutation = useMutation({
    mutationFn: (values: any) =>
      createAccount({
        name: values.name,
        initial_balance: values.initial_balance,
        strategy_id: values.strategy_id,
        trade_amount: values.trade_amount,
        exchange_filter: values.exchange_filter || undefined,
        stock_scope: values.stock_scope ?? 'all',
        target_stocks: values.target_stocks ?? '',
        kline_level: values.kline_level ?? 'day',
        top_n: values.top_n ?? 3,
        min_score: values.min_score ?? 0,
        max_positions: values.max_positions ?? 5,
        max_per_position_pct: values.max_per_position_pct ?? 20,
        diversify_sectors: values.diversify_sectors ?? false,
        stop_percent: values.stop_percent ?? -5,
        take_profit_percent: values.take_profit_percent ?? 10,
        smart_pricing: values.smart_pricing ?? true,
        slippage_pct: values.slippage_pct ?? 0.3,
        order_timeout_min: values.order_timeout_min ?? 5,
      }),
    onSuccess: () => {
      message.success('交易账户创建成功')
      setCreateModalOpen(false)
      createForm.resetFields()
      queryClient.invalidateQueries({ queryKey: ['trade-accounts'] })
    },
    onError: (e: any) => {
      message.error(e.message)
    },
  })

  const deleteMutation = useMutation({
    mutationFn: (id: number) => deleteAccount(id),
    onSuccess: () => {
      message.success('删除成功')
      queryClient.invalidateQueries({ queryKey: ['trade-accounts'] })
    },
    onError: (e: any) => {
      message.error(e.message)
    },
  })

  const updateMutation = useMutation({
    mutationFn: ({ id, ...values }: any) =>
      updateAccount(id, {
        name: values.name,
        strategy_id: values.strategy_id,
        trade_amount: values.trade_amount,
        exchange_filter: values.exchange_filter || undefined,
        stock_scope: values.stock_scope ?? 'all',
        target_stocks: values.target_stocks ?? '',
        kline_level: values.kline_level ?? 'day',
        top_n: values.top_n ?? 3,
        min_score: values.min_score ?? 0,
        max_positions: values.max_positions ?? 5,
        max_per_position_pct: values.max_per_position_pct ?? 20,
        diversify_sectors: values.diversify_sectors ?? false,
        stop_percent: values.stop_percent ?? -5,
        take_profit_percent: values.take_profit_percent ?? 10,
        smart_pricing: values.smart_pricing ?? true,
        slippage_pct: values.slippage_pct ?? 0.3,
        order_timeout_min: values.order_timeout_min ?? 5,
      }),
    onSuccess: () => {
      message.success('交易账户更新成功')
      setEditingAccount(null)
      setCreateModalOpen(false)
      createForm.resetFields()
      queryClient.invalidateQueries({ queryKey: ['trade-accounts'] })
    },
    onError: (e: any) => {
      message.error(e.message)
    },
  })

  const toggleMutation = useMutation({
    mutationFn: (v: { id: number; enabled: boolean }) => toggleAccount(v.id, v.enabled),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['trade-accounts'] })
    },
    onError: (e: any) => {
      message.error(e.message)
    },
  })

  const handleCreateAccount = (values: any) => {
    if (editingAccount) {
      updateMutation.mutate({ id: editingAccount.id, ...values })
    } else {
      createMutation.mutate(values)
    }
  }

  const handleDelete = (id: number, name: string) => {
    Modal.confirm({
      title: '确认删除',
      content: `确定要删除交易账户"${name}"吗？`,
      onOk: () => deleteMutation.mutate(id),
    })
  }

  const openEdit = (account: TradeAccount) => {
    setEditingAccount(account)
    createForm.setFieldsValue({
      name: account.name,
      initial_balance: account.initial_balance,
      strategy_id: account.strategy_id,
      trade_amount: account.trade_amount,
      exchange_filter: account.exchange_filter,
      stock_scope: account.stock_scope,
      target_stocks: account.target_stocks,
      kline_level: account.kline_level,
      top_n: account.top_n,
      min_score: account.min_score,
      max_positions: account.max_positions,
      max_per_position_pct: account.max_per_position_pct,
      diversify_sectors: account.diversify_sectors,
      stop_percent: account.stop_percent,
      take_profit_percent: account.take_profit_percent,
      smart_pricing: account.smart_pricing,
      slippage_pct: account.slippage_pct,
      order_timeout_min: account.order_timeout_min,
    })
    setCreateModalOpen(true)
  }

  const accounts = accountsData?.items || []
  const strategies = strategiesData || []

  const columns = [
    {
      title: '名称',
      dataIndex: 'name',
      key: 'name',
      width: 160,
    },
    {
      title: '策略',
      dataIndex: 'strategy_id',
      key: 'strategy_id',
      width: 120,
      render: (v: string) => v || '-',
    },
    {
      title: '初始资金',
      dataIndex: 'initial_balance',
      key: 'initial_balance',
      width: 120,
      render: (v: number) => `¥${v.toLocaleString()}`,
    },
    {
      title: '可用现金',
      dataIndex: 'cash',
      key: 'cash',
      width: 120,
      render: (v: number) => `¥${v.toLocaleString()}`,
    },
    {
      title: '每信号金额',
      dataIndex: 'trade_amount',
      key: 'trade_amount',
      width: 110,
      render: (v: number) => (v ? `¥${v.toLocaleString()}` : '¥10,000'),
    },
    {
      title: '启用',
      key: 'enabled',
      width: 70,
      render: (_: any, record: TradeAccount) => (
        <Switch
          checked={record.status === 'running'}
          loading={togglingId === record.id}
          onChange={(checked) => {
            setTogglingId(record.id)
            toggleMutation.mutate(
              { id: record.id, enabled: checked },
              { onSettled: () => setTogglingId(null) }
            )
          }}
        />
      ),
    },
    {
      title: '状态',
      dataIndex: 'status',
      key: 'status',
      width: 90,
      render: (v: string) => {
        const cfg = statusConfig[v] || { color: 'default', text: v || '运行中' }
        return <Tag color={cfg.color}>{cfg.text}</Tag>
      },
    },
    {
      title: '操作',
      key: 'action',
      width: 180,
      render: (_: any, record: TradeAccount) => (
        <Space>
          <Button type="link" size="small" icon={<EyeOutlined />} onClick={() => navigate(`/trade-center/${record.id}`)}>
            详情
          </Button>
          <Button type="link" size="small" icon={<EditOutlined />} onClick={() => openEdit(record)}>
            编辑
          </Button>
          <Button type="link" size="small" danger icon={<DeleteOutlined />} onClick={() => handleDelete(record.id, record.name)}>
            删除
          </Button>
        </Space>
      ),
    },
  ]

  return (
    <div>
      <Card
        title="交易账户"
        extra={
          <Button type="primary" icon={<PlusOutlined />} onClick={() => { setEditingAccount(null); createForm.resetFields(); setCreateModalOpen(true) }}>
            新建账户
          </Button>
        }
      >
        <Table
          dataSource={accounts}
          columns={columns}
          rowKey="id"
          loading={isLoading}
          size="middle"
          pagination={{ pageSize: 10, showSizeChanger: true }}
        />
      </Card>

      <Modal
        title={editingAccount ? '编辑交易账户' : '新建交易账户'}
        open={createModalOpen}
        onCancel={() => { setCreateModalOpen(false); setEditingAccount(null) }}
        footer={null}
        width={520}
      >
        <Form form={createForm} layout="vertical" onFinish={handleCreateAccount}>
          <Form.Item name="name" label="账户名称" rules={[{ required: true, message: '请输入账户名称' }]}>
            <Input placeholder="如：趋势策略账户" />
          </Form.Item>
          {!editingAccount && (
          <Form.Item name="initial_balance" label="初始资金" rules={[{ required: true, message: '请输入初始资金' }]}>
            <InputNumber style={{ width: '100%' }} min={1000} step={10000} precision={2} prefix="¥" />
          </Form.Item>
          )}
          <Form.Item name="strategy_id" label="绑定策略">
            <Select
              placeholder="选择策略（可选）"
              allowClear
              options={strategies.map((s: any) => ({ label: `${s.name} (${s.code})`, value: s.code }))}
            />
          </Form.Item>
          <Form.Item name="trade_amount" label="每信号投资额">
            <InputNumber style={{ width: '100%' }} min={1000} step={5000} precision={2} prefix="¥" placeholder="默认 10,000" />
          </Form.Item>
          <Form.Item name="exchange_filter" label="交易所">
            <Select
              placeholder="选择交易所（可选）"
              allowClear
              options={[
                { label: '上海+深圳', value: 'SH,SZ' },
                { label: '上海', value: 'SH' },
                { label: '深圳', value: 'SZ' },
              ]}
            />
          </Form.Item>
          <Divider plain>选股范围</Divider>
          <Form.Item name="stock_scope" label="股票范围" initialValue="all">
            <Select>
              <Select.Option value="all">全市场（沪深港）</Select.Option>
              <Select.Option value="shsz">沪深</Select.Option>
              <Select.Option value="hk">港股</Select.Option>
              <Select.Option value="watchlist">自选列表</Select.Option>
              <Select.Option value="targets">指定股票</Select.Option>
            </Select>
          </Form.Item>
          <Form.Item noStyle shouldUpdate={(prev, cur) => prev.stock_scope !== cur.stock_scope}>
            {({ getFieldValue }) =>
              getFieldValue('stock_scope') === 'targets' ? (
                <Form.Item name="target_stocks" label="指定股票代码">
                  <Input.TextArea rows={2} placeholder='["600519.SH","000001.SZ"]' />
                </Form.Item>
              ) : null
            }
          </Form.Item>
          <Form.Item name="kline_level" label="K线周期" initialValue="day">
            <Select>
              <Select.Option value="1min">1分钟</Select.Option>
              <Select.Option value="5min">5分钟</Select.Option>
              <Select.Option value="30min">30分钟</Select.Option>
              <Select.Option value="day">1天</Select.Option>
              <Select.Option value="week">1周</Select.Option>
              <Select.Option value="month">1月</Select.Option>
            </Select>
          </Form.Item>
          <Collapse ghost style={{ marginBottom: 16 }}>
            <Collapse.Panel header="高级配置" key="1">
              <Form.Item name="top_n" label="取前N个信号" initialValue={3}>
                <InputNumber min={0} max={20} style={{ width: '100%' }} />
              </Form.Item>
              <Form.Item name="min_score" label="最小分数阈值" initialValue={0}>
                <InputNumber min={0} max={1} step={0.05} style={{ width: '100%' }} />
              </Form.Item>
              <Form.Item name="max_positions" label="最大同时持仓" initialValue={5}>
                <InputNumber min={1} max={50} style={{ width: '100%' }} />
              </Form.Item>
              <Form.Item name="max_per_position_pct" label="单笔最大资金占比(%)" initialValue={20}>
                <InputNumber min={1} max={100} style={{ width: '100%' }} />
              </Form.Item>
              <Form.Item name="diversify_sectors" label="板块分散" valuePropName="checked" initialValue={false}>
                <Switch />
              </Form.Item>
              <Form.Item name="stop_percent" label="止损百分比(%)" initialValue={-5}>
                <InputNumber min={-20} max={0} style={{ width: '100%' }} />
              </Form.Item>
              <Form.Item name="take_profit_percent" label="止盈百分比(%)" initialValue={10}>
                <InputNumber min={0} max={100} style={{ width: '100%' }} />
              </Form.Item>
              <Form.Item name="smart_pricing" label="智能定价" valuePropName="checked" initialValue={true}>
                <Switch />
              </Form.Item>
              <Form.Item name="slippage_pct" label="滑点优化(%)" initialValue={0.3}>
                <InputNumber min={0} max={5} step={0.1} style={{ width: '100%' }} />
              </Form.Item>
              <Form.Item name="order_timeout_min" label="限价单超时(分钟)" initialValue={5}>
                <InputNumber min={1} max={60} style={{ width: '100%' }} />
              </Form.Item>
            </Collapse.Panel>
          </Collapse>
          <Button type="primary" htmlType="submit" block loading={createMutation.isPending || updateMutation.isPending}>
            {editingAccount ? '保存修改' : '创建账户'}
          </Button>
        </Form>
      </Modal>
    </div>
  )
}
