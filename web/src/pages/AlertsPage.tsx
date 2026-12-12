import React, { useState } from 'react'
import { Typography, Table, Tag, Button, message, Popconfirm, Space } from 'antd'
import { CheckOutlined, DeleteOutlined, CheckCircleOutlined } from '@ant-design/icons'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { fetchAlerts, fetchUnreadCount, markAlertRead, markAllAlertsRead, deleteAlert } from '../api/alerts'
import type { Alert } from '../types'

const { Title } = Typography

const LEVEL_COLORS: Record<string, string> = {
  error: 'red',
  warning: 'orange',
  info: 'blue',
}

export default function AlertsPage() {
  const queryClient = useQueryClient()
  const [unreadOnly, setUnreadOnly] = useState(false)

  const { data: alerts = [], isLoading } = useQuery({
    queryKey: ['alerts', unreadOnly],
    queryFn: () => fetchAlerts(unreadOnly),
  })

  const { data: unreadCount } = useQuery({
    queryKey: ['alerts', 'unread-count'],
    queryFn: fetchUnreadCount,
    refetchInterval: 30000,
  })

  const invalidate = () => {
    queryClient.invalidateQueries({ queryKey: ['alerts'] })
    queryClient.invalidateQueries({ queryKey: ['alerts', 'unread-count'] })
  }

  const readMut = useMutation({
    mutationFn: markAlertRead,
    onSuccess: invalidate,
    onError: (err: Error) => message.error(err.message),
  })

  const readAllMut = useMutation({
    mutationFn: markAllAlertsRead,
    onSuccess: invalidate,
    onError: (err: Error) => message.error(err.message),
  })

  const deleteMut = useMutation({
    mutationFn: deleteAlert,
    onSuccess: invalidate,
    onError: (err: Error) => message.error(err.message),
  })

  const columns = [
    {
      title: '类型',
      dataIndex: 'type',
      width: 100,
      render: (v: string) => {
        const labels: Record<string, string> = { stop_loss: '止损', take_profit: '止盈', task_failed: '任务失败' }
        return <span style={{ fontFamily: 'monospace', fontSize: 12 }}>{labels[v] || v}</span>
      },
    },
    {
      title: '级别',
      dataIndex: 'level',
      width: 80,
      render: (v: string) => <Tag color={LEVEL_COLORS[v] || 'default'}>{v.toUpperCase()}</Tag>,
    },
    {
      title: '标题',
      dataIndex: 'title',
      ellipsis: true,
      render: (v: string, r: Alert) => (
        <span style={{ fontWeight: r.is_read ? 400 : 600, color: r.is_read ? '#666' : '#000' }}>{v}</span>
      ),
    },
    {
      title: '消息',
      dataIndex: 'message',
      ellipsis: true,
    },
    {
      title: '时间',
      dataIndex: 'created_at',
      width: 170,
      render: (v: string) => {
        const d = new Date(v)
        return d.toLocaleString('zh-CN', { month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit', second: '2-digit' })
      },
    },
    {
      title: '操作',
      width: 130,
      render: (_: any, r: Alert) => (
        <Space size="small">
          {!r.is_read && (
            <Button type="link" size="small" icon={<CheckOutlined />} onClick={() => readMut.mutate(r.id)}>
              标为已读
            </Button>
          )}
          <Popconfirm title="确定删除？" onConfirm={() => deleteMut.mutate(r.id)} okText="确定" cancelText="取消">
            <Button type="link" size="small" danger icon={<DeleteOutlined />}>删除</Button>
          </Popconfirm>
        </Space>
      ),
    },
  ]

  return (
    <div>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 20 }}>
        <Title level={4} style={{ margin: 0 }}>
          系统告警 {unreadCount !== undefined && unreadCount > 0 && <span style={{ fontSize: 14, color: '#ff4d4f', fontWeight: 400 }}>（{unreadCount} 条未读）</span>}
        </Title>
        <Space>
          <Button type={unreadOnly ? 'primary' : 'default'} onClick={() => setUnreadOnly(!unreadOnly)}>
            {unreadOnly ? '显示全部' : '仅未读'}
          </Button>
          <Button icon={<CheckCircleOutlined />} onClick={() => readAllMut.mutate()} loading={readAllMut.isPending}>
            标记全部已读
          </Button>
        </Space>
      </div>

      <div style={{ background: 'var(--app-surface)', borderRadius: 12, padding: 24, boxShadow: 'var(--app-shadow)' }}>
        <Table
          dataSource={alerts}
          columns={columns}
          rowKey="id"
          loading={isLoading}
          pagination={{ pageSize: 20, showSizeChanger: true, showTotal: (t: number) => `共 ${t} 条` }}
          size="middle"
        />
      </div>
    </div>
  )
}
