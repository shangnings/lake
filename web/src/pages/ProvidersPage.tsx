import React, { useState } from 'react'
import { Typography, Table, Switch, Modal, Form, Input, Button, message, Spin, Popconfirm } from 'antd'
import { PlusOutlined, SettingOutlined, DeleteOutlined, CheckCircleOutlined, CloseCircleOutlined, ExperimentOutlined } from '@ant-design/icons'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { fetchProviders, createProvider, updateProvider, activateProvider, deleteProvider, testProvider } from '../api/providers'
import type { TestProviderResult } from '../api/providers'
import type { Provider } from '../types'

const { Title } = Typography
const { TextArea } = Input

const PROVIDER_LABELS: Record<string, string> = {
  tickflow: 'TickFlow',
  snowball: '雪球',
  sina: '新浪财经',
  eastmoney: '东方财富',
  akshare: 'AKShare',
}

const PROVIDER_CONFIG_HINTS: Record<string, { fields: Record<string, string>; placeholder: string }> = {
  tickflow: {
    fields: { api_key: 'TickFlow API Key' },
    placeholder: '{"api_key": "***"}',
  },
  snowball: {
    fields: { token: '雪球 Cookie 中的 xq_a_token 值' },
    placeholder: '{"token": "***"}',
  },
  sina: {
    fields: {},
    placeholder: '{}',
  },
  eastmoney: {
    fields: {},
    placeholder: '{}',
  },
  akshare: {
    fields: {},
    placeholder: '{}',
  },
}

export default function ProvidersPage() {
  const queryClient = useQueryClient()
  const [editing, setEditing] = useState<Provider | null>(null)
  const [creating, setCreating] = useState(false)
  const [modalOpen, setModalOpen] = useState(false)
  const [form] = Form.useForm()
  const [createForm] = Form.useForm()

  const { data: list = [], isLoading } = useQuery({
    queryKey: ['providers'],
    queryFn: fetchProviders,
  })

  const activateMut = useMutation({
    mutationFn: activateProvider,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['providers'] })
      message.success('已切换数据源')
    },
    onError: (err: Error) => message.error(err.message),
  })

  const updateMut = useMutation({
    mutationFn: (v: { id: number; data: Partial<Provider> }) => updateProvider(v.id, v.data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['providers'] })
      message.success('配置已更新')
      setModalOpen(false)
    },
    onError: (err: Error) => message.error(err.message),
  })

  const createMut = useMutation({
    mutationFn: createProvider,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['providers'] })
      message.success('数据源已添加')
      setCreating(false)
      createForm.resetFields()
    },
    onError: (err: Error) => message.error(err.message),
  })

  const deleteMut = useMutation({
    mutationFn: deleteProvider,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['providers'] })
      message.success('已删除')
    },
    onError: (err: Error) => message.error(err.message),
  })

  const [togglingId, setTogglingId] = useState<number | null>(null)
  const [testingId, setTestingId] = useState<number | null>(null)
  const [testResult, setTestResult] = useState<{ id: number; result: TestProviderResult } | null>(null)

  const testMut = useMutation({
    mutationFn: testProvider,
    onSuccess: (result, id) => {
      setTestingId(null)
      setTestResult({ id, result })
    },
    onError: (err: Error) => {
      setTestingId(null)
      message.error(`测试失败: ${err.message}`)
    },
  })

  const openEdit = (r: Provider) => {
    setEditing(r)
    let prettyConfig = r.config
    try {
      prettyConfig = JSON.stringify(JSON.parse(r.config), null, 2)
    } catch {}
    form.setFieldsValue({ config: prettyConfig })
    setModalOpen(true)
  }

  const handleEditSubmit = async () => {
    const values = await form.validateFields()
    let config = values.config
    try {
      const parsed = JSON.parse(values.config)
      config = JSON.stringify(parsed)
    } catch {}
    if (editing) {
      updateMut.mutate({ id: editing.id, data: { ...editing, config } })
    }
  }

  const handleCreateSubmit = async () => {
    const values = await createForm.validateFields()
    let config = values.config || '{}'
    try {
      const parsed = JSON.parse(config)
      config = JSON.stringify(parsed)
    } catch {}
    createMut.mutate({ name: values.name, label: values.label, config, is_active: false })
  }

  const toggleActive = (checked: boolean, r: Provider) => {
    if (!checked) return
    if (r.is_active) return
    setTogglingId(r.id)
    activateMut.mutate(r.id, { onSettled: () => setTogglingId(null) })
  }

  const columns = [
    {
      title: '名称',
      dataIndex: 'name',
      width: 100,
      render: (v: string) => <span style={{ fontFamily: 'monospace' }}>{v}</span>,
    },
    {
      title: '显示名',
      dataIndex: 'label',
      render: (v: string) => PROVIDER_LABELS[v] || v,
    },
    {
      title: '启用',
      width: 80,
      render: (_: any, r: Provider) => (
        <Switch
          checked={r.is_active}
          loading={togglingId === r.id}
          onChange={(checked) => toggleActive(checked, r)}
        />
      ),
    },
    {
      title: '配置',
      dataIndex: 'config',
      ellipsis: true,
      width: 300,
      render: (v: string) => {
        try {
          const cfg = JSON.parse(v)
          const keys = Object.keys(cfg)
          return <span style={{ color: '#888', fontSize: 12 }}>{keys.map(k => `${k}: ${cfg[k] ? '***' : '未设置'}`).join(', ')}</span>
        } catch {
          return <span style={{ color: 'var(--app-muted)' }}>配置为空</span>
        }
      },
    },
    {
      title: '操作',
      width: 240,
      render: (_: any, r: Provider) => (
        <span>
          <span onClick={() => openEdit(r)} style={{ color: '#667eea', cursor: 'pointer', fontSize: 13, marginRight: 12 }}>
            <SettingOutlined style={{ marginRight: 4 }} />配置
          </span>
          <span
            onClick={() => {
              if (testingId === r.id) return
              setTestingId(r.id)
              testMut.mutate(r.id)
            }}
            style={{ color: testingId === r.id ? '#999' : '#52c41a', cursor: testingId === r.id ? 'default' : 'pointer', fontSize: 13, marginRight: 12 }}
          >
            <ExperimentOutlined style={{ marginRight: 4 }} />
            {testingId === r.id ? '测试中...' : '测试'}
          </span>
          <Popconfirm title="确定删除？" onConfirm={() => deleteMut.mutate(r.id)} okText="确定" cancelText="取消">
            <span style={{ color: '#ff4d4f', cursor: 'pointer', fontSize: 13 }}>
              <DeleteOutlined style={{ marginRight: 4 }} />删除
            </span>
          </Popconfirm>
        </span>
      ),
    },
  ]

  if (isLoading) return <Spin size="large" style={{ display: 'block', marginTop: 120 }} />

  const hint = editing ? PROVIDER_CONFIG_HINTS[editing.name] : null

  return (
    <div>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 20 }}>
        <Title level={4} style={{ margin: 0 }}>数据源管理</Title>
        <Button type="primary" icon={<PlusOutlined />} onClick={() => setCreating(true)}>新建数据源</Button>
      </div>

      <div style={{ background: 'var(--app-surface)', borderRadius: 12, padding: 24, boxShadow: 'var(--app-shadow)' }}>
        <Table dataSource={list} columns={columns} rowKey="id" pagination={false} size="middle" />
      </div>

      {/* 编辑配置弹窗 */}
      <Modal
        title={`编辑配置 - ${editing?.label || editing?.name || ''}`}
        open={modalOpen}
        onOk={handleEditSubmit}
        onCancel={() => setModalOpen(false)}
        okText="保存"
        cancelText="取消"
        destroyOnClose
        width={600}
      >
        <Form form={form} layout="vertical" style={{ marginTop: 16 }}>
          <div style={{ marginBottom: 16, padding: '8px 12px', background: 'rgba(47, 129, 247, 0.1)', borderRadius: 8, border: '1px solid rgba(47, 129, 247, 0.24)', fontSize: 13, color: 'var(--app-text)' }}>
            <div style={{ fontWeight: 600, marginBottom: 4 }}>{editing?.label || editing?.name} 配置说明</div>
            {hint && Object.keys(hint.fields).length > 0 ? (
              <ul style={{ margin: '4px 0 0', paddingLeft: 16 }}>
                {Object.entries(hint.fields).map(([key, desc]) => (
                  <li key={key}><code>{key}</code> — {desc}</li>
                ))}
              </ul>
            ) : (
              <span>无需特殊配置</span>
            )}
          </div>
          <Form.Item name="config" label="配置 (JSON)" rules={[{ required: true, message: '请输入 JSON 配置' }]}>
            <TextArea rows={10} placeholder={hint?.placeholder || '{}'} />
          </Form.Item>
        </Form>
      </Modal>

      {/* 新建数据源弹窗 */}
      <Modal
        title="新建数据源"
        open={creating}
        onOk={handleCreateSubmit}
        onCancel={() => { setCreating(false); createForm.resetFields() }}
        okText="创建"
        cancelText="取消"
        destroyOnClose
        width={500}
      >
        <Form form={createForm} layout="vertical" style={{ marginTop: 16 }}>
          <Form.Item name="name" label="名称（英文标识）" rules={[{ required: true, message: '请输入唯一标识' }]}>
            <Input placeholder="如 tickflow, my_provider" />
          </Form.Item>
          <Form.Item name="label" label="显示名" rules={[{ required: true, message: '请输入显示名' }]}>
            <Input placeholder="如 我的数据源" />
          </Form.Item>
          <Form.Item name="config" label="配置 (JSON)">
            <TextArea rows={6} placeholder='{"api_key": "your-key"}' />
          </Form.Item>
        </Form>
      </Modal>

      {/* 测试结果弹窗 */}
      <Modal
        title={`数据源测试结果 - ${testResult?.result?.name || ''}`}
        open={!!testResult}
        onCancel={() => setTestResult(null)}
        footer={<Button onClick={() => setTestResult(null)}>关闭</Button>}
        width={500}
      >
        {testResult && (
          <div style={{ padding: 16 }}>
            <div style={{ display: 'flex', alignItems: 'center', gap: 8, marginBottom: 16 }}>
              <span style={{ fontWeight: 600, fontSize: 15 }}>测试结果：</span>
              {testResult.result.success ? (
                <span style={{ color: '#52c41a' }}><CheckCircleOutlined style={{ marginRight: 4 }} />成功</span>
              ) : (
                <span style={{ color: '#ff4d4f' }}><CloseCircleOutlined style={{ marginRight: 4 }} />失败</span>
              )}
            </div>
            {testResult.result.latency_ms !== undefined && (
              <div style={{ marginBottom: 8, fontSize: 14 }}>
                <span style={{ color: '#888', marginRight: 8 }}>延迟：</span>
                <span>{testResult.result.latency_ms}ms</span>
              </div>
            )}
            {testResult.result.stock_code && (
              <div style={{ marginBottom: 8, fontSize: 14 }}>
                <span style={{ color: '#888', marginRight: 8 }}>测试股票：</span>
                <span style={{ fontFamily: 'monospace' }}>{testResult.result.stock_code}</span>
              </div>
            )}
            {testResult.result.price !== undefined && (
              <div style={{ marginBottom: 8, fontSize: 14 }}>
                <span style={{ color: '#888', marginRight: 8 }}>最新价：</span>
                <span style={{ fontFamily: 'monospace', fontSize: 18, fontWeight: 600, color: '#cf1322' }}>
                  ¥{testResult.result.price.toFixed(2)}
                </span>
              </div>
            )}
            {testResult.result.error && (
              <div style={{ marginTop: 12, padding: '8px 12px', background: 'rgba(255, 77, 79, 0.09)', borderRadius: 6, border: '1px solid rgba(255, 77, 79, 0.25)', fontSize: 13, color: '#ff7875' }}>
                <div style={{ fontWeight: 600, marginBottom: 4 }}>错误信息</div>
                {testResult.result.error}
              </div>
            )}
          </div>
        )}
      </Modal>
    </div>
  )
}
