import React, { useState } from 'react'
import { Typography, Table, Button, Space, Tag, message, Spin, Modal, Switch } from 'antd'
import { PlusOutlined, PlayCircleOutlined, EditOutlined, DeleteOutlined, ReloadOutlined, EyeOutlined } from '@ant-design/icons'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { useNavigate } from 'react-router-dom'
import { fetchTasks, createTask, updateTask, deleteTask, executeTask, retryTask, toggleTask } from '../api/tasks'
import { fetchSectors } from '../api/sectors'
import { fetchStrategies } from '../api/strategies'
import TaskModal from '../components/TaskModal'
import type { Task, Platform } from '../types'

const { Title } = Typography

export default function TasksPage() {
  const queryClient = useQueryClient()
  const navigate = useNavigate()
  const [modalOpen, setModalOpen] = useState(false)
  const [editing, setEditing] = useState<Task | null>(null)
  const [activeTaskId, setActiveTaskId] = useState<number | null>(null)
  const [page, setPage] = useState(1)
  const [size] = useState(20)

  const { data: taskResp, isLoading } = useQuery({
    queryKey: ['tasks', page, size],
    queryFn: () => fetchTasks(page, size),
  })
  const tasks = taskResp?.items
  const total = taskResp?.total || 0
  const { data: sectors } = useQuery({ queryKey: ['sectors'], queryFn: fetchSectors })
  const { data: strategies } = useQuery({ queryKey: ['strategies'], queryFn: fetchStrategies })

  const createMut = useMutation({
    mutationFn: createTask,
    onSuccess: () => { queryClient.invalidateQueries({ queryKey: ['tasks'] }); message.success('创建成功') },
    onError: (err: Error) => message.error(err.message),
  })

  const updateMut = useMutation({
    mutationFn: (v: { id: number; data: Partial<Task> }) => updateTask(v.id, v.data),
    onSuccess: () => { queryClient.invalidateQueries({ queryKey: ['tasks'] }); message.success('更新成功') },
    onError: (err: Error) => message.error(err.message),
  })

  const deleteMut = useMutation({
    mutationFn: deleteTask,
    onSuccess: () => { queryClient.invalidateQueries({ queryKey: ['tasks'] }); message.success('删除成功') },
  })

  const executeMut = useMutation({
    mutationFn: executeTask,
    onSuccess: (_, id) => {
      message.success('任务已触发执行')
      setActiveTaskId(id)
      const interval = setInterval(() => {
        queryClient.invalidateQueries({ queryKey: ['tasks'] })
        queryClient.invalidateQueries({ queryKey: ['taskResults', id] })
      }, 2000)
      setTimeout(() => clearInterval(interval), 30000)
    },
    onError: (err: Error) => message.error(err.message),
  })

  const retryMut = useMutation({
    mutationFn: retryTask,
    onSuccess: () => message.success('任务已重试'),
  })

  const toggleMut = useMutation({
    mutationFn: toggleTask,
    onSuccess: () => { queryClient.invalidateQueries({ queryKey: ["tasks"] }) },
  })

  const handleSubmit = (values: any) => {
    if (editing) {
      updateMut.mutate({ id: editing.id, data: values })
    } else {
      createMut.mutate(values)
    }
    setEditing(null)
  }

  const openCreate = () => {
    setEditing(null)
    setModalOpen(true)
  }

  const openEdit = (r: Task) => {
    setEditing(r)
    setModalOpen(true)
  }

  const statusTag = (status: string) => {
    const map: Record<string, [string, string]> = {
      enabled: ['success', '启用'],
      running: ['processing', '运行中'],
      pending: ['default', '等待中'],
      success: ['success', '成功'],
      failed: ['error', '失败'],
      disabled: ['default', '停用'],
    }
    const [color, label] = map[status] || ['default', status]
    return <Tag color={color}>{label}</Tag>
  }

  const taskColumns = [
    { title: '任务名称', dataIndex: 'name' },
    { title: '策略', dataIndex: 'strategy_name' },
    { title: 'K线周期', dataIndex: 'kline_level', render: (v: string) => ({ "1min": "1分钟", "5min": "5分钟", "30min": "30分钟", day: "1天", week: "1周", month: "1月" })[v] || v || "1天" },
    { title: '调度', dataIndex: 'cron_expr', width: 140,
      render: (v: string) => v || "0 10 * * *" },
    { title: '结果', dataIndex: 'result_count' },
    { title: '启用', dataIndex: 'is_enabled', width: 80,
      render: (v: boolean, r: Task) => (
        <Switch checked={v} size="small"
          onChange={() => { toggleMut.mutate(r.id) }}
        />
      ),
    },
    {
      title: '操作',
      width: 360,
      render: (_: any, r: Task) => (
        <Space>
          <Button type="primary" size="small" icon={<PlayCircleOutlined />}
            loading={executeMut.isPending && activeTaskId === r.id}
            onClick={() => executeMut.mutate(r.id)}>执行</Button>
          <Button size="small" icon={<EyeOutlined />} onClick={() => navigate(`/tasks/${r.id}`)}>详情</Button>
          <Button size="small" icon={<EditOutlined />} onClick={() => openEdit(r)}>编辑</Button>
          <Button size="small" icon={<ReloadOutlined />} onClick={() => retryMut.mutate(r.id)}>重试</Button>
          <Button size="small" danger icon={<DeleteOutlined />} onClick={() => {
            Modal.confirm({ title: '确认删除', content: `确定删除任务「${r.name}」？`, onOk: () => deleteMut.mutate(r.id) })
          }}>删除</Button>
        </Space>
      ),
    },
  ]

  if (isLoading) return <Spin size="large" style={{ display: 'block', marginTop: 120 }} />

  return (
    <div>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 20 }}>
        <Title level={4} style={{ margin: 0 }}>任务管理</Title>
        <Button type="primary" icon={<PlusOutlined />} onClick={openCreate}>新建任务</Button>
      </div>

      <div style={{ background: 'var(--app-surface)', borderRadius: 12, padding: 24, boxShadow: 'var(--app-shadow)' }}>
        <Table
          dataSource={tasks}
          columns={taskColumns}
          rowKey="id"
          pagination={{ current: page, pageSize: size, total, showTotal: (t) => `共 ${t} 条`, onChange: (p) => setPage(p) }}
          size="middle"
        />
      </div>

      <TaskModal
        open={modalOpen}
        onClose={() => { setModalOpen(false); setEditing(null) }}
        onSubmit={handleSubmit}
        editing={editing}
        strategies={strategies?.map((s) => ({ code: s.code, name: s.name })) || []}
        sectors={sectors?.map((s) => ({ id: s.id, name: s.name })) || []}
      />
    </div>
  )
}
