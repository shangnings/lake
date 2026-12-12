import React, { useState, useMemo, useCallback } from 'react'
import {
  Typography,
  Tag,
  Card,
  Calendar,
  Badge,
  Button,
  Spin,
  Empty,
  Collapse,
  message,
  Tooltip,
} from 'antd'
import {
  ReloadOutlined,
  EnvironmentOutlined,
  ClockCircleOutlined,
  DatabaseOutlined,
  CalendarOutlined,
} from '@ant-design/icons'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import dayjs from 'dayjs'
import isoWeek from 'dayjs/plugin/isoWeek'
import 'dayjs/locale/zh-cn'
import { fetchCalendarEvents } from '../api/calendar'
import type { CalendarEvent } from '../types'

dayjs.extend(isoWeek)
dayjs.locale('zh-cn')

const { Title, Text } = Typography

// ─── Constants ───────────────────────────────────────────────────────────────

const TYPE_COLORS: Record<string, string> = {
  '经济数据': 'blue',
  '行业会议': 'green',
  '高峰论坛': 'purple',
  '赛事活动': 'red',
  '其他会议': 'orange',
}

const FILTER_TABS = ['全部', '行业会议', '经济数据', '高峰论坛', '赛事活动', '其他会议']
const IMPORTANT_MACRO_PATTERN = /美联储议息|FOMC|联邦基金利率目标|CPI|PPI/i

// ─── Helpers ─────────────────────────────────────────────────────────────────

/** Extract display time from an event for the selected date. */
function formatEventTime(event: CalendarEvent): string {
  const s = event.start_date
  if (!s) return '全天'
  // Try ISO datetime: "2026-06-11T20:30:00Z" or "2026-06-11T00:00:00Z"
  if (s.includes('T')) {
    const t = s.split('T')[1]
    const time = t.length >= 5 ? t.substring(0, 5) : ''
    // If time is 00:00, it's an all-day event
    if (time === '00:00') return '全天'
    return time
  }
  // Try space-separated: "2026-06-11 20:30:00"
  if (s.includes(' ')) {
    const t = s.split(' ')[1]
    const time = t.length >= 5 ? t.substring(0, 5) : ''
    if (time === '00:00') return '全天'
    return time
  }
  return '全天'
}

// ─── Component ───────────────────────────────────────────────────────────────

export default function CalendarPage() {
  const queryClient = useQueryClient()
  const today = dayjs()

  // Which date is currently selected (clicked) on the calendar
  const [selectedDate, setSelectedDate] = useState<dayjs.Dayjs>(today)

  // Active filter tab
  const [activeFilter, setActiveFilter] = useState('全部')

  // Start / end for the API query
  const [dateRange, setDateRange] = useState<{ start: string; end: string }>(() => ({
    start: today.startOf('month').format('YYYY-MM-DD'),
    end: today.endOf('month').format('YYYY-MM-DD'),
  }))

  // ── Data fetching ───────────────────────────────────────────────────────

  const calendarQueryKey = ['calendar-events', dateRange.start, dateRange.end]
  const { data: eventsByDate = [], isLoading, isFetching } = useQuery({
    queryKey: calendarQueryKey,
    queryFn: () => fetchCalendarEvents(dateRange.start, dateRange.end),
  })

  const refreshMut = useMutation({
    mutationFn: () => fetchCalendarEvents(dateRange.start, dateRange.end, true),
    onSuccess: (data) => {
      queryClient.setQueryData(calendarQueryKey, data)
      message.success('财经日历已从东方财富更新')
    },
    onError: (error: Error) => message.error(error.message || '财经日历更新失败'),
  })

  // ── Derived state ───────────────────────────────────────────────────────

  /** Set of date strings (YYYY-MM-DD) that have at least one event. */
  const datesWithEvents = useMemo(() => {
    const s = new Set<string>()
    eventsByDate.forEach((d) => {
      if (d.events.length > 0) s.add(d.date)
    })
    return s
  }, [eventsByDate])

  const importantMacroDates = useMemo(() => {
    const dates = new Set<string>()
    eventsByDate.forEach((day) => {
      if (day.events.some((event) => IMPORTANT_MACRO_PATTERN.test(event.event_name))) {
        dates.add(day.date)
      }
    })
    return dates
  }, [eventsByDate])

  /** Events for the currently selected date, filtered by the active tab. */
  const selectedDateStr = selectedDate.format('YYYY-MM-DD')
  const displayEvents = useMemo(() => {
    const dayData = eventsByDate.find((d) => d.date === selectedDateStr)
    const events = dayData?.events ?? []
    if (activeFilter === '全部') return events
    return events.filter((e) => e.event_type === activeFilter)
  }, [eventsByDate, selectedDateStr, activeFilter])

  const selectedDayEvents = useMemo(
    () => eventsByDate.find((d) => d.date === selectedDateStr)?.events ?? [],
    [eventsByDate, selectedDateStr],
  )

  const rangeEventCount = useMemo(() => {
    const codes = new Set<string>()
    eventsByDate.forEach((day) => day.events.forEach((event) => codes.add(event.event_code)))
    return codes.size
  }, [eventsByDate])

  const filterCounts = useMemo(() => {
    const counts: Record<string, number> = { 全部: selectedDayEvents.length }
    selectedDayEvents.forEach((event) => {
      counts[event.event_type] = (counts[event.event_type] || 0) + 1
    })
    return counts
  }, [selectedDayEvents])

  /** Formatted date title e.g. "2026年6月11日 星期四" */
  const dateTitle = selectedDate.format('YYYY年M月D日 dddd')

  // ── Handlers ────────────────────────────────────────────────────────────

  const handleToday = useCallback(() => {
    const d = dayjs()
    setSelectedDate(d)
    setDateRange({ start: d.format('YYYY-MM-DD'), end: d.format('YYYY-MM-DD') })
  }, [])

  const handleThisWeek = useCallback(() => {
    const d = dayjs()
    setSelectedDate(d)
    setDateRange({
      start: d.startOf('isoWeek').format('YYYY-MM-DD'),
      end: d.endOf('isoWeek').format('YYYY-MM-DD'),
    })
  }, [])

  const handleThisMonth = useCallback(() => {
    const d = dayjs()
    setSelectedDate(d)
    setDateRange({
      start: d.startOf('month').format('YYYY-MM-DD'),
      end: d.endOf('month').format('YYYY-MM-DD'),
    })
  }, [])

  const handleDateSelect = useCallback((date: dayjs.Dayjs) => {
    setSelectedDate(date)
  }, [])

  const handlePanelChange = useCallback((date: dayjs.Dayjs) => {
    // User navigated to a different month → refetch
    setDateRange({
      start: date.startOf('month').format('YYYY-MM-DD'),
      end: date.endOf('month').format('YYYY-MM-DD'),
    })
  }, [])

  // ── Calendar cell render (dot indicator) ────────────────────────────────

  const cellRender = useCallback(
    (current: dayjs.Dayjs, info: { type: string; originNode: React.ReactNode }) => {
      if (info.type === 'date') {
        const dateStr = current.format('YYYY-MM-DD')
        if (importantMacroDates.has(dateStr)) {
          return (
            <Tooltip title="美联储议息 / CPI / PPI 等重点宏观事件">
              <div className="calendar-key-date" style={{ position: 'relative' }}>
                {info.originNode}
                <span className="calendar-key-date-dot" />
              </div>
            </Tooltip>
          )
        }
        if (datesWithEvents.has(dateStr)) {
          return (
            <div style={{ position: 'relative' }}>
              {info.originNode}
              <Badge
                status="success"
                size="default"
                style={{ position: 'absolute', top: 1, right: 1, transform: 'scale(0.5)', transformOrigin: 'top right' }}
              />
            </div>
          )
        }
      }
      return info.originNode
    },
    [datesWithEvents, importantMacroDates],
  )

  // Valid range: ±1 year from today
  const validRange: [dayjs.Dayjs, dayjs.Dayjs] = [
    today.subtract(1, 'year'),
    today.add(1, 'year'),
  ]

  // ── Render ──────────────────────────────────────────────────────────────

  return (
    <div style={{ display: 'flex', flexDirection: 'column', height: '100%' }}>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start', marginBottom: 14, flexShrink: 0 }}>
        <div>
          <Title level={4} style={{ margin: 0 }}>财经日历</Title>
          <Text type="secondary" style={{ fontSize: 12 }}>
            东方财富财经事件 · 页面优先读取本地数据库，定时同步更新
          </Text>
        </div>
        <Button
          icon={<ReloadOutlined />}
          onClick={() => refreshMut.mutate()}
          loading={refreshMut.isPending}
        >
          立即更新
        </Button>
      </div>

      <div style={{ display: 'flex', alignItems: 'center', gap: 8, marginBottom: 14, flexShrink: 0 }}>
        <Button size="small" icon={<CalendarOutlined />} onClick={handleToday}>今天</Button>
        <Button size="small" onClick={handleThisWeek}>本周</Button>
        <Button size="small" onClick={handleThisMonth}>本月</Button>
        <Tag icon={<DatabaseOutlined />} color="blue" style={{ marginLeft: 4 }}>
          数据库缓存
        </Tag>
        {isFetching && !refreshMut.isPending && (
          <Text type="secondary" style={{ fontSize: 12 }}>正在读取...</Text>
        )}
      </div>

      <div style={{ display: 'grid', gridTemplateColumns: 'repeat(4, minmax(0, 1fr))', gap: 10, marginBottom: 14, flexShrink: 0 }}>
        {[
          { label: '选中日期事件', value: selectedDayEvents.length, tone: '#2f81f7' },
          { label: '当前区间事件', value: rangeEventCount, tone: '#13a8a8' },
          { label: '有事件天数', value: datesWithEvents.size, tone: '#e38200' },
          { label: '数据来源', value: '东方财富', tone: '#8b5cf6' },
        ].map((item) => (
          <div
            key={item.label}
            style={{
              padding: '10px 14px',
              borderRadius: 10,
              border: '1px solid var(--app-border)',
              background: 'var(--app-surface)',
              boxShadow: 'var(--app-shadow)',
            }}
          >
            <div style={{ fontSize: 11, color: 'var(--app-muted)' }}>{item.label}</div>
            <div style={{ marginTop: 4, color: item.tone, fontSize: 18, fontWeight: 750 }}>
              {item.value}
            </div>
          </div>
        ))}
      </div>

      <div style={{ display: 'flex', gap: 16, flex: 1, minHeight: 0 }}>
        <div style={{ width: '34%', minWidth: 320, flexShrink: 0 }}>
          <Card
            styles={{ body: { padding: 10 } }}
            style={{ borderRadius: 12, boxShadow: 'var(--app-shadow)' }}
          >
            <Calendar
              fullscreen={false}
              value={selectedDate}
              onSelect={handleDateSelect}
              onPanelChange={handlePanelChange}
              cellRender={cellRender}
              validRange={validRange}
            />
            <div style={{ display: 'flex', gap: 18, padding: '8px 4px 2px', fontSize: 11, color: 'var(--app-muted)' }}>
              <span style={{ display: 'inline-flex', alignItems: 'center', gap: 6 }}>
                <span className="calendar-legend-dot calendar-legend-dot-red" />
                美联储议息 / CPI / PPI
              </span>
              <span style={{ display: 'inline-flex', alignItems: 'center', gap: 6 }}>
                <span className="calendar-legend-dot calendar-legend-dot-green" />
                其他财经事件
              </span>
            </div>
          </Card>
        </div>

        <div style={{ flex: 1, minWidth: 0, overflowY: 'auto' }}>
          <Card
            style={{ borderRadius: 12, boxShadow: 'var(--app-shadow)' }}
          >
            <div style={{ marginBottom: 16, display: 'flex', flexWrap: 'wrap', gap: 8 }}>
              {FILTER_TABS.map((tab) => (
                <Button
                  key={tab}
                  type={activeFilter === tab ? 'primary' : 'default'}
                  size="small"
                  onClick={() => setActiveFilter(tab)}
                  disabled={tab !== '全部' && !filterCounts[tab]}
                >
                  {tab}
                  {filterCounts[tab] ? ` ${filterCounts[tab]}` : ''}
                </Button>
              ))}
            </div>

            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 16 }}>
              <Title level={5} style={{ margin: 0 }}>{dateTitle}</Title>
              <Tag>{displayEvents.length} 项</Tag>
            </div>

            {isLoading ? (
              <Spin style={{ display: 'block', margin: '60px auto' }} />
            ) : displayEvents.length > 0 ? (
              <div>
                {displayEvents.map((event, idx) => {
                  const color = TYPE_COLORS[event.event_type] ?? 'default'
                  return (
                    <div
                      key={`${event.event_code}-${idx}`}
                      style={{
                        border: '1px solid var(--app-border)',
                        borderRadius: 8,
                        padding: '12px 16px',
                        marginBottom: 12,
                        background: 'var(--app-surface-alt)',
                      }}
                    >
                      <div
                        style={{
                          display: 'flex',
                          alignItems: 'center',
                          gap: 12,
                          marginBottom: 6,
                          flexWrap: 'wrap',
                        }}
                      >
                        <span style={{
                          display: 'inline-flex',
                          alignItems: 'center',
                          gap: 5,
                          color: 'var(--app-muted)',
                          fontSize: 13,
                          whiteSpace: 'nowrap',
                          fontFamily: 'monospace',
                          fontWeight: 600,
                        }}>
                          <ClockCircleOutlined />
                          {formatEventTime(event)}
                        </span>
                        <Text strong style={{ fontSize: 14 }}>
                          {event.event_name}
                        </Text>
                        <Tag color={color}>{event.event_type}</Tag>
                      </div>

                      {(event.city || event.sponsor_name) && (
                        <div
                          style={{
                            display: 'flex',
                            gap: 16,
                            fontSize: 12,
                            color: 'var(--app-muted)',
                            marginBottom: event.content ? 6 : 0,
                          }}
                        >
                          {event.city && <span><EnvironmentOutlined /> {event.city}</span>}
                          {event.sponsor_name && (
                            <span>主办方: {event.sponsor_name}</span>
                          )}
                        </div>
                      )}

                      {event.content && (
                        <Collapse
                          ghost
                          size="small"
                          items={[
                            {
                              key: 'content',
                              label: <span style={{ fontSize: 12 }}>详情</span>,
                              children: (
                                <div
                                  style={{
                                    fontSize: 13,
                                    lineHeight: 1.8,
                                    whiteSpace: 'pre-wrap',
                                    color: 'var(--app-text)',
                                  }}
                                >
                                  {event.content}
                                </div>
                              ),
                            },
                          ]}
                        />
                      )}
                    </div>
                  )
                })}
              </div>
            ) : (
              <Empty
                description="当天暂无财经事件"
                style={{ margin: '40px 0' }}
              />
            )}
          </Card>
        </div>
      </div>
    </div>
  )
}
