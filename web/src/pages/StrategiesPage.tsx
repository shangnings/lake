import React, { useState } from 'react'
import { Typography, Table, Button, Space, Tag, Modal, Form, Input, message, Spin, Switch, Alert } from 'antd'
import { PlusOutlined, EditOutlined, CodeOutlined, CopyOutlined } from '@ant-design/icons'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { fetchStrategies, registerStrategy, updateStrategy } from '../api/strategies'
import type { Strategy } from '../types'

const { Title } = Typography
const { TextArea } = Input

export default function StrategiesPage() {
  const queryClient = useQueryClient()
  const [modalOpen, setModalOpen] = useState(false)
  const [editing, setEditing] = useState<Strategy | null>(null)
  const [formulaOpen, setFormulaOpen] = useState(false)
  const [formulaStrategy, setFormulaStrategy] = useState<Strategy | null>(null)
  const [form] = Form.useForm()

  const { data: strategies, isLoading } = useQuery({ queryKey: ['strategies'], queryFn: fetchStrategies })

  const createMut = useMutation({
    mutationFn: registerStrategy,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['strategies'] })
      message.success('注册成功')
      setModalOpen(false)
    },
    onError: (err: Error) => message.error(err.message),
  })

  const updateMut = useMutation({
    mutationFn: (v: { id: number; data: Partial<Strategy> }) => updateStrategy(v.id, v.data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['strategies'] })
      message.success('更新成功')
      setModalOpen(false)
    },
    onError: (err: Error) => message.error(err.message),
  })

  const toggleMut = useMutation({
    mutationFn: (v: { id: number; is_active: boolean }) => updateStrategy(v.id, { is_active: v.is_active }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['strategies'] })
    },
  })

  const openCreate = () => {
    setEditing(null)
    form.resetFields()
    setModalOpen(true)
  }

  const openEdit = (r: Strategy) => {
    setEditing(r)
    let configVal = r.config_json || ''
    try {
      configVal = JSON.stringify(JSON.parse(configVal), null, 2)
    } catch {}
    form.setFieldsValue({ ...r, config_json: configVal })
    setModalOpen(true)
  }

  const handleSubmit = async () => {
    const values = await form.validateFields()
    if (editing) {
      updateMut.mutate({ id: editing.id, data: values })
    } else {
      createMut.mutate(values)
    }
    form.resetFields()
  }

  const openFormula = (strategy: Strategy) => {
    setFormulaStrategy(strategy)
    setFormulaOpen(true)
  }

  const copyFormula = async () => {
    const formula = formulaStrategy?.formula || ''
    if (!formula) {
      message.warning('当前策略没有配置同花顺公式')
      return
    }

    try {
      if (navigator.clipboard?.writeText) {
        await navigator.clipboard.writeText(formula)
      } else {
        const textarea = document.createElement('textarea')
        textarea.value = formula
        textarea.style.position = 'fixed'
        textarea.style.opacity = '0'
        document.body.appendChild(textarea)
        textarea.select()
        const copied = document.execCommand('copy')
        document.body.removeChild(textarea)
        if (!copied) throw new Error('copy failed')
      }
      message.success('公式已复制')
    } catch {
      message.error('复制失败，请手动选择公式文本复制')
    }
  }

  const columns = [
    { title: '策略名称', dataIndex: 'name' },
    { title: '策略 ID', dataIndex: 'code' },
    { title: '版本', dataIndex: 'version', width: 80 },
    {
      title: '状态',
      dataIndex: 'is_active',
      width: 100,
      render: (v: boolean, r: Strategy) => (
        <Switch
          checked={v}
          size="small"
          loading={toggleMut.isPending}
          onChange={(checked) => toggleMut.mutate({ id: r.id, is_active: checked })}
        />
      ),
    },
    {
      title: '操作',
      width: 220,
      render: (_: any, r: Strategy) => (
        <Space>
          <Button type="link" size="small" icon={<EditOutlined />} onClick={() => openEdit(r)}>编辑</Button>
          <Button type="link" size="small" icon={<CodeOutlined />} onClick={() => openFormula(r)}>同花顺公式</Button>
        </Space>
      ),
    },
  ]

  if (isLoading) return <Spin size="large" style={{ display: 'block', marginTop: 120 }} />

  return (
    <div>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 20 }}>
        <Title level={4} style={{ margin: 0 }}>策略管理</Title>
        <Button type="primary" icon={<PlusOutlined />} onClick={openCreate}>注册策略</Button>
      </div>

      <div style={{ background: 'var(--app-surface)', borderRadius: 12, padding: 24, boxShadow: 'var(--app-shadow)' }}>
        <Table
          dataSource={strategies}
          columns={columns}
          rowKey="id"
          pagination={false}
          size="middle"
        />
      </div>

      <Modal
        title={editing ? '编辑策略' : '注册新策略'}
        open={modalOpen}
        onCancel={() => setModalOpen(false)}
        onOk={handleSubmit}
        okText={editing ? '保存' : '注册'}
        cancelText="取消"
        destroyOnClose
        width={640}
      >
        <Form form={form} layout="vertical" style={{ marginTop: 16 }}>
          <Form.Item name="code" label="策略 ID" rules={[{ required: true }]}>
            <Input placeholder="例如：momentum" disabled={!!editing} />
          </Form.Item>
          <Form.Item name="name" label="策略名称" rules={[{ required: true }]}>
            <Input placeholder="例如：趋势策略" />
          </Form.Item>
          <Form.Item name="version" label="版本">
            <Input placeholder="v1.0" />
          </Form.Item>
          <Form.Item name="description" label="描述">
            <Input.TextArea rows={3} placeholder="策略描述" />
          </Form.Item>
          {editing && (
            <Form.Item name="config_json" label="策略配置 (JSON)">
              <TextArea rows={10} />
            </Form.Item>
          )}
        </Form>
      </Modal>

      <Modal
        title={`同花顺公式 · ${formulaStrategy?.name || ''}`}
        open={formulaOpen}
        onCancel={() => setFormulaOpen(false)}
        width={820}
        footer={(
          <Space>
            <Button icon={<CopyOutlined />} onClick={copyFormula} disabled={!formulaStrategy?.formula}>
              复制公式
            </Button>
            <Button type="primary" onClick={() => setFormulaOpen(false)}>关闭</Button>
          </Space>
        )}
      >
        <Alert
          type="info"
          showIcon
          message="只读参考公式"
          description="公式用于同花顺客户端复核或人工选股；Lake 的实际筛选和评分仍由 Go 策略执行。不同同花顺版本如提示语法错误，请在公式编辑器中按本机版本微调。"
          style={{ marginBottom: 16 }}
        />
        {formulaStrategy?.formula ? (
          <Input.TextArea
            value={formulaStrategy.formula}
            readOnly
            autoSize={{ minRows: 16, maxRows: 30 }}
            style={{ fontFamily: 'monospace', fontSize: 13 }}
          />
        ) : (
          <Tag>未配置公式</Tag>
        )}
      </Modal>
    </div>
  )
}
