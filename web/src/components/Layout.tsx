import React, { useState } from 'react'
import { Button, Layout as AntLayout, Menu, Tooltip } from 'antd'
import {
  BarChartOutlined,
  CalendarOutlined,
  HeartOutlined,
  AppstoreOutlined,
  StockOutlined,
  ScheduleOutlined,
  ThunderboltOutlined,
  ApiOutlined,
  WarningOutlined,
  DollarOutlined,
  UnorderedListOutlined,
  DashboardOutlined,
  MoonOutlined,
  SunOutlined,
} from '@ant-design/icons'
import { Outlet, useNavigate, useLocation } from 'react-router-dom'
import { useThemeMode } from '../theme/ThemeContext'

const { Sider, Content } = AntLayout

const menuItems = [
  { key: '/', icon: <DashboardOutlined />, label: '数据概览' },
  { key: '/watchlist', icon: <HeartOutlined />, label: '自选' },
  { key: '/chan', icon: <UnorderedListOutlined />, label: '缠论分析' },
  { key: '/calendar', icon: <CalendarOutlined />, label: '财经日历' },
  { key: '/positions', icon: <WarningOutlined />, label: '持仓管理' },
  { key: '/trade-center', icon: <DollarOutlined />, label: '交易中心' },
  { key: '/sim', icon: <DollarOutlined />, label: '模拟交易' },
  { key: '/sectors', icon: <AppstoreOutlined />, label: '板块管理' },
  { key: '/stocks', icon: <StockOutlined />, label: '股票池' },
  { key: '/tasks', icon: <ScheduleOutlined />, label: '任务管理' },
  { key: '/backtest', icon: <BarChartOutlined />, label: '回测系统' },
  { key: '/strategies', icon: <ThunderboltOutlined />, label: '策略管理' },
  { key: '/providers', icon: <ApiOutlined />, label: '数据源管理' },
]

export default function Layout() {
  const navigate = useNavigate()
  const location = useLocation()
  const { mode, toggleMode } = useThemeMode()
  const [collapsed, setCollapsed] = useState(true)
  const dark = mode === 'dark'
  const isChartWorkspace = location.pathname === '/watchlist' || location.pathname.startsWith('/chan')

  return (
    <AntLayout style={{ minHeight: '100vh' }}>
      <Sider
        width={224}
        collapsedWidth={64}
        collapsible
        collapsed={collapsed}
        onCollapse={setCollapsed}
        style={{
          position: 'relative',
          background: 'var(--app-sidebar-bg)',
          borderRight: '1px solid var(--app-border)',
        }}
      >
        <div style={{ minHeight: 82, padding: collapsed ? '18px 11px' : '18px 16px', color: 'var(--app-sidebar-text)', borderBottom: '1px solid var(--app-border)' }}>
          <div style={{ display: 'flex', alignItems: 'center', gap: 10, whiteSpace: 'nowrap' }}>
            <div style={{
              width: 38,
              height: 38,
              flexShrink: 0,
              display: 'grid',
              placeItems: 'center',
              borderRadius: 10,
              background: 'linear-gradient(135deg, #2f81f7 0%, #19c2c8 100%)',
              boxShadow: '0 8px 24px rgba(47, 129, 247, 0.28)',
              fontSize: 18,
              fontWeight: 800,
            }}>
              缠
            </div>
            {!collapsed && (
              <div>
                <div style={{ fontSize: 17, fontWeight: 750, letterSpacing: 0.4 }}>Lake 缠论图谱</div>
                <div style={{ fontSize: 10, color: 'var(--app-muted)', marginTop: 3 }}>笔 · 中枢 · 买卖点</div>
              </div>
            )}
          </div>
        </div>
        <Menu
          theme={dark ? 'dark' : 'light'}
          mode="inline"
          selectedKeys={['/' + location.pathname.split('/')[1]]}
          items={menuItems}
          onClick={({ key }) => navigate(key)}
          style={{
            height: 'calc(100vh - 150px)',
            overflowY: 'auto',
            background: 'transparent',
            borderInlineEnd: 'none',
            paddingTop: 8,
          }}
        />
        <div style={{ position: 'absolute', left: 10, right: 10, bottom: 58 }}>
          <Tooltip title={dark ? '切换为白色主题' : '切换为黑色主题'} placement="right">
            <Button
              block
              type="text"
              icon={dark ? <SunOutlined /> : <MoonOutlined />}
              onClick={toggleMode}
              style={{
                color: 'var(--app-sidebar-text)',
                border: '1px solid var(--app-border)',
                background: 'var(--app-surface-alt)',
              }}
            >
              {!collapsed && (dark ? '白色主题' : '黑色主题')}
            </Button>
          </Tooltip>
        </div>
      </Sider>
      <AntLayout style={{ background: isChartWorkspace ? 'var(--app-workspace-bg)' : 'var(--app-bg)' }}>
        <Content
          style={{
            margin: isChartWorkspace ? 8 : 24,
            overflow: isChartWorkspace ? 'hidden' : 'auto',
            display: 'flex',
            flexDirection: 'column',
            height: isChartWorkspace ? 'calc(100vh - 16px)' : 'calc(100vh - 48px)',
            color: 'var(--app-text)',
          }}
        >
          <Outlet />
        </Content>
      </AntLayout>
    </AntLayout>
  )
}
