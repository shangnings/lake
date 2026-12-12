import React, { useState } from 'react'
import { Typography, Table, Button, Tag, Modal, message, Spin } from 'antd'
import { RedoOutlined } from '@ant-design/icons'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { fetchSectors, deleteSector, updateAllSectors } from '../api/sectors'
import type { Sector } from '../types'

const { Title } = Typography

export default function SectorsPage() {
  const queryClient = useQueryClient()
  const [deleteId, setDeleteId] = useState<number | null>(null)

  const { data: sectors, isLoading } = useQuery({ queryKey: ['sectors'], queryFn: fetchSectors })

  const deleteMut = useMutation({
    mutationFn: deleteSector,
    onSuccess: () => { queryClient.invalidateQueries({ queryKey: ['sectors'] }); message.success('删除成功') },
  })

  const updateMut = useMutation({
    mutationFn: updateAllSectors,
    onMutate: () => {
      queryClient.cancelQueries({ queryKey: ['sectors'] })
    },
    onSuccess: (res) => {
      queryClient.invalidateQueries({ queryKey: ['sectors'] })
      message.success(res.message)
    },
    onError: (err: Error) => {
      message.error(err.message || '更新失败')
    },
  })

  const handleUpdate = () => {
    Modal.confirm({
      title: '更新板块数据',
      content: '确定要重新拉取板块数据吗？这将清空当前板块列表。',
      onOk: () => updateMut.mutate(),
    })
  }

  const handleDelete = (id: number) => {
    Modal.confirm({
      title: '确认删除',
      content: '删除后不可恢复，是否继续？',
      onOk: () => deleteMut.mutate(id),
    })
  }

  const columns = [
    { title: '板块名称', dataIndex: 'name' },
    { title: '编码', dataIndex: 'code' },
    {
      title: '类型',
      dataIndex: 'type',
      render: (v: string) => <Tag color={v === 'concept' ? 'blue' : 'green'}>{v === 'concept' ? '概念' : '行业'}</Tag>,
    },
    {
      title: '状态',
      dataIndex: 'status',
      render: (v: string) => <Tag color={v === 'active' ? 'success' : 'default'}>{v === 'active' ? '活跃' : '停用'}</Tag>,
    },
    {
      title: '操作',
      width: 160,
      render: (_: any, r: Sector) => (
        <Button type="link" size="small" danger onClick={() => handleDelete(r.id)}>删除</Button>
      ),
    },
  ]

  if (isLoading) return <Spin size="large" style={{ display: 'block', marginTop: 120 }} />

  return (
    <div>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 20 }}>
        <Title level={4} style={{ margin: 0 }}>板块管理</Title>
        <Button
          type="primary"
          icon={<RedoOutlined />}
          onClick={handleUpdate}
          loading={updateMut.isPending}
          disabled={updateMut.isPending}
        >
          更新板块数据
        </Button>
      </div>

      <div style={{ background: 'var(--app-surface)', borderRadius: 12, padding: 24, boxShadow: 'var(--app-shadow)' }}>
        <Table dataSource={sectors} columns={columns} rowKey="id" pagination={false} size="middle" />
      </div>
    </div>
  )
}
