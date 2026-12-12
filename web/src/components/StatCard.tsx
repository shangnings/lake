import React from 'react'
import { Card, Statistic } from 'antd'
import { ArrowUpOutlined } from '@ant-design/icons'

interface Props {
  title: string
  value: number | string
  suffix?: string
  color?: string
}

export default function StatCard({ title, value, suffix, color }: Props) {
  return (
    <Card
      style={{
        background: `linear-gradient(135deg, ${color || '#667eea'} 0%, ${color ? color + 'cc' : '#764ba2'} 100%)`,
        borderRadius: 12,
      }}
    >
      <Statistic
        title={<span style={{ color: 'rgba(255,255,255,0.85)', fontSize: 13 }}>{title}</span>}
        value={value}
        suffix={suffix}
        valueStyle={{ color: '#fff', fontSize: 32, fontWeight: 700 }}
      />
    </Card>
  )
}
