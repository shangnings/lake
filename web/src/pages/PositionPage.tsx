import React, { useState } from 'react'
import { Typography, Table, Button, Space, Tag, message, Spin, Modal, Form, Input, InputNumber, Tabs, DatePicker } from 'antd'
import { PlusOutlined, EditOutlined, CloseOutlined } from '@ant-design/icons'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { fetchPositionList, createPosition, updatePosition, closePosition } from '../api/positions'
import type { Position } from '../types'
import dayjs from 'dayjs'

const { Title } = Typography

export default function PositionPage() {
  const queryClient = useQueryClient()
  const [modalOpen, setModalOpen] = useState(false)
  const [closeModalOpen, setCloseModalOpen] = useState(false)
  const [closingPosition, setClosingPosition] = useState<Position | null>(null)
  const [editing, setEditing] = useState<Position | null>(null)
  const [tabKey, setTabKey] = useState('holding')

  const statusFilter = tabKey === 'holding' ? 'holding' : tabKey === 'stopped' ? 'stopped' : tabKey === 'closed' ? 'closed' : undefined

  const { data: resp, isLoading } = useQuery({
    queryKey: ['positions', statusFilter],
    queryFn: () => fetchPositionList(statusFilter),
  })
  const items = resp?.items
  const total = resp?.total || 0

  const createMut = useMutation({
    mutationFn: createPosition,
    onSuccess: () => { queryClient.invalidateQueries({ queryKey: ['positions'] }); message.success('创建成功') },
    onError: (err: Error) => message.error(err.message),
  })

  const updateMut = useMutation({
    mutationFn: (v: { id: number; data: Partial<Position> }) => updatePosition(v.id, v.data),
    onSuccess: () => { queryClient.invalidateQueries({ queryKey: ['positions'] }); message.success('更新成功') },
    onError: (err: Error) => message.error(err.message),
  })

  const closeMut = useMutation({
    mutationFn: (v: { id: number; data: { close_price: number; closed_at?: string } }) => closePosition(v.id, v.data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['positions'] })
      queryClient.invalidateQueries({ queryKey: ['position-stats'] })
      message.success('平仓成功')
    },
    onError: (err: Error) => message.error(err.message),
  })

  const handleSubmit = (values: any) => {
    const payload = { ...values }
    if (payload.buy_date) {
      payload.buy_date = payload.buy_date.toISOString()
    }
    if (editing) {
      updateMut.mutate({ id: editing.id, data: payload })
    } else {
      createMut.mutate(payload)
    }
    setEditing(null)
    setModalOpen(false)
  }

  const handleClose = (values: any) => {
    if (!closingPosition) return
    const data: { close_price: number; closed_at?: string } = {
      close_price: values.close_price,
    }
    if (values.closed_at) {
      data.closed_at = values.closed_at.toISOString()
    }
    closeMut.mutate({ id: closingPosition.id, data })
    setClosingPosition(null)
    setCloseModalOpen(false)
  }

  const openCreate = () => {
    setEditing(null)
    setModalOpen(true)
  }

  const openEdit = (r: Position) => {
    setEditing(r)
    setModalOpen(true)
  }

  const openCloseModal = (r: Position) => {
    setClosingPosition(r)
    setCloseModalOpen(true)
  }

  const statusTag = (status: string) => {
    const map: Record<string, [string, string]> = {
      holding: ['blue', '持仓中'],
      stopped: ['red', '已止损'],
      closed: ['default', '已清仓'],
    }
    const [color, label] = map[status] || ['default', status]
    return <Tag color={color}>{label}</Tag>
  }

  const profitRender = (v?: number) => {
    if (v === undefined || v === null) return '-'
    const formatted = v.toFixed(2)
    const color = v > 0 ? '#52c41a' : v < 0 ? '#ff4d4f' : undefined
    return <span style={{ color, fontWeight: 500 }}>{v > 0 ? '+' : ''}{formatted}</span>
  }

  const columns = [
    { title: '股票代码', dataIndex: 'stock_code', width: 120 },
    { title: '股票名称', dataIndex: 'stock_name', width: 140 },
    { title: '持仓数量', dataIndex: 'shares', width: 100, render: (v: number) => v ? v.toLocaleString() : '-' },
    { title: '成本价', dataIndex: 'cost_price', width: 100, render: (v: number) => v?.toFixed(2) },
    { title: '止损比例', dataIndex: 'stop_percent', width: 100, render: (v: number) => `${v}%` },
    { title: '止损价', dataIndex: 'stop_price', width: 100, render: (v: number) => v?.toFixed(2) },
    { title: '状态', dataIndex: 'status', width: 90, render: (v: string) => statusTag(v) },
    ...(tabKey !== 'holding' ? [
      { title: '盈亏', dataIndex: 'profit', width: 120, render: profitRender },
    ] : []),
    { title: '触发价', dataIndex: 'triggered_price', width: 100, render: (v?: number) => v ? v.toFixed(2) : '-' },
    {
      title: '创建时间', dataIndex: 'created_at', width: 170,
      render: (v: string) => v ? new Date(v).toLocaleString('zh-CN') : '-',
    },
    {
      title: '备注', dataIndex: 'memo', ellipsis: true,
      render: (v?: string) => v || '-',
    },
    {
      title: '操作',
      width: 180,
      render: (_: any, r: Position) => (
        <Space>
          {r.status === 'holding' ? (
            <Button size="small" icon={<CloseOutlined />} onClick={() => openCloseModal(r)}>平仓</Button>
          ) : (
            <Button size="small" icon={<EditOutlined />} onClick={() => openEdit(r)}>编辑</Button>
          )}
        </Space>
      ),
    },
  ]

  if (isLoading) return <Spin size="large" style={{ display: 'block', marginTop: 120 }} />

  return (
    <div>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 20 }}>
        <Title level={4} style={{ margin: 0 }}>持仓管理</Title>
        <Button type="primary" icon={<PlusOutlined />} onClick={openCreate}>新建持仓</Button>
      </div>

      <Tabs
        activeKey={tabKey}
        onChange={setTabKey}
        items={[
          { key: 'holding', label: '持仓中' },
          { key: 'stopped', label: '已止损' },
          { key: 'closed', label: '已清仓' },
        ]}
        style={{ marginBottom: 16 }}
      />

      <div style={{ background: 'var(--app-surface)', borderRadius: 12, padding: 24, boxShadow: 'var(--app-shadow)' }}>
        <Table
          dataSource={items}
          columns={columns}
          rowKey="id"
          pagination={{ pageSize: 20, total, showTotal: (t) => `共 ${t} 条` }}
          size="middle"
        />
      </div>

      <PositionFormModal
        open={modalOpen}
        editing={editing}
        onClose={() => { setModalOpen(false); setEditing(null) }}
        onSubmit={handleSubmit}
      />

      <CloseModal
        open={closeModalOpen}
        position={closingPosition}
        onClose={() => { setCloseModalOpen(false); setClosingPosition(null) }}
        onSubmit={handleClose}
      />
    </div>
  )
}

function PositionFormModal({
  open,
  editing,
  onClose,
  onSubmit,
}: {
  open: boolean
  editing: Position | null
  onClose: () => void
  onSubmit: (values: any) => void
}) {
  const [form] = Form.useForm()

  React.useEffect(() => {
    if (open && editing) {
      form.setFieldsValue({
        stock_code: editing.stock_code,
        stock_name: editing.stock_name,
        shares: editing.shares,
        cost_price: editing.cost_price,
        buy_date: editing.buy_date ? dayjs(editing.buy_date) : undefined,
        stop_percent: editing.stop_percent,
        memo: editing.memo,
      })
    }
    if (open && !editing) {
      form.resetFields()
    }
  }, [open, editing])

  const handleOk = async () => {
    const values = await form.validateFields()
    onSubmit(values)
    form.resetFields()
  }

  return (
    <Modal
      title={editing ? '编辑持仓' : '新建持仓'}
      open={open}
      onOk={handleOk}
      onCancel={onClose}
      okText={editing ? '保存' : '创建'}
      cancelText="取消"
      destroyOnClose
    >
      <Form form={form} layout="vertical" style={{ marginTop: 16 }}>
        <Form.Item name="stock_code" label="股票代码" rules={[{ required: true, message: '请输入股票代码' }]}>
          <Input placeholder="例如: 600000" />
        </Form.Item>
        <Form.Item name="stock_name" label="股票名称" rules={[{ required: true, message: '请输入股票名称' }]}>
          <Input placeholder="例如: 浦发银行" />
        </Form.Item>
        <Form.Item name="shares" label="持仓数量（股）" rules={[{ required: true, message: '请输入持仓数量' }]}>
          <InputNumber style={{ width: '100%' }} min={1} step={100} placeholder="输入持仓股数" />
        </Form.Item>
        <Form.Item name="cost_price" label="成本价" rules={[{ required: true, message: '请输入成本价' }]}>
          <InputNumber style={{ width: '100%' }} min={0} step={0.01} precision={2} placeholder="输入成本价" />
        </Form.Item>
        <Form.Item name="stop_percent" label="止损比例（%）" rules={[{ required: true, message: '请输入止损比例' }]}>
          <InputNumber
            style={{ width: '100%' }}
            step={0.1}
            precision={1}
            placeholder="例如: -5 表示下跌 5% 止损"
          />
        </Form.Item>
        <Form.Item name="buy_date" label="买入时间">
          <DatePicker showTime style={{ width: '100%' }} placeholder="选择买入时间" />
        </Form.Item>
        <Form.Item name="memo" label="备注">
          <Input placeholder="可选备注信息" />
        </Form.Item>
      </Form>
    </Modal>
  )
}

function CloseModal({
  open,
  position,
  onClose,
  onSubmit,
}: {
  open: boolean
  position: Position | null
  onClose: () => void
  onSubmit: (values: any) => void
}) {
  const [form] = Form.useForm()

  React.useEffect(() => {
    if (open) {
      form.setFieldsValue({
        close_price: position?.cost_price || undefined,
        closed_at: dayjs(),
      })
    }
  }, [open, position])

  const handleOk = async () => {
    const values = await form.validateFields()
    onSubmit(values)
    form.resetFields()
  }

  return (
    <Modal
      title={`平仓 - ${position?.stock_name || ''}`}
      open={open}
      onOk={handleOk}
      onCancel={onClose}
      okText="确认平仓"
      cancelText="取消"
      destroyOnClose
    >
      <Form form={form} layout="vertical" style={{ marginTop: 16 }}>
        <Form.Item name="close_price" label="平仓价" rules={[{ required: true, message: '请输入平仓价' }]}>
          <InputNumber style={{ width: '100%' }} min={0} step={0.01} precision={2} placeholder="输入平仓价" />
        </Form.Item>
        <Form.Item name="closed_at" label="平仓时间">
          <DatePicker showTime style={{ width: '100%' }} placeholder="选择平仓时间" />
        </Form.Item>
      </Form>
    </Modal>
  )
}
