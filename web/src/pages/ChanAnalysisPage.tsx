import React, { useState, useCallback } from 'react'
import { Typography, Input, Select, Button, Space, message, Tag, Card } from 'antd'
import { SearchOutlined, ReloadOutlined } from '@ant-design/icons'
import { useQuery } from '@tanstack/react-query'
import { fetchChanAnalysis } from '../api/chan'
import StockQuoteChart from '../components/StockQuoteChart'
import type { ChanAnalysis } from '../types'

const { Title, Text } = Typography
const { Option } = Select

// ─── 汇总信息卡片 ───
function SummaryCard({ data }: { data: ChanAnalysis }) {
  const biCount = data.bi_list?.length ?? 0
  const zsCount = data.zhongshu_list?.length ?? 0
  const bspCount = data.bsp_list?.length ?? 0
  const klineCount = data.klines?.length ?? 0
  const buyCount = data.bsp_list?.filter((b) => b.is_buy).length ?? 0
  const sellCount = bspCount - buyCount

  return (
    <div className="flex flex-wrap gap-3 mt-4">
      <div className="flex-1 min-w-[120px] rounded-xl border border-gray-800 bg-gray-900/60 px-4 py-3">
        <div className="text-xs text-gray-500">K 线数</div>
        <div className="text-xl font-bold text-blue-400 font-mono">{klineCount}</div>
      </div>
      <div className="flex-1 min-w-[120px] rounded-xl border border-purple-900/50 bg-gray-900/60 px-4 py-3">
        <div className="text-xs text-gray-500">笔</div>
        <div className="text-xl font-bold text-purple-400 font-mono">{biCount}</div>
      </div>
      <div className="flex-1 min-w-[120px] rounded-xl border border-orange-900/50 bg-gray-900/60 px-4 py-3">
        <div className="text-xs text-gray-500">中枢</div>
        <div className="text-xl font-bold text-orange-400 font-mono">{zsCount}</div>
      </div>
      <div className="flex-1 min-w-[160px] rounded-xl border border-gray-800 bg-gray-900/60 px-4 py-3">
        <div className="text-xs text-gray-500">买卖点</div>
        <div className="text-xl font-bold font-mono">
          <span className="text-green-400">买 {buyCount}</span>
          <span className="mx-2">/</span>
          <span className="text-red-400">卖 {sellCount}</span>
        </div>
      </div>
    </div>
  )
}

// ─── 买卖点详情表格 ───
function BSPDetailTable({ data }: { data: ChanAnalysis }) {
  if (!data.bsp_list?.length) {
    return (
      <Card title="买卖点明细" className="mt-4 rounded-xl border-gray-800 bg-gray-900/40" size="small">
        <div className="text-gray-500 py-6 text-center">暂无买卖点</div>
      </Card>
    )
  }
  return (
    <Card
      title={`买卖点明细（共 ${data.bsp_list.length} 个）`}
      className="mt-4 rounded-xl border-gray-800 bg-gray-900/40"
      size="small"
      extra={<Tag color="blue">缠论三点买卖</Tag>}
    >
      <div className="overflow-x-auto">
        <table className="w-full text-sm">
          <thead>
            <tr className="border-b border-gray-800 text-gray-400">
              <th className="py-2 px-3 text-left font-medium">#</th>
              <th className="py-2 px-3 text-left font-medium">类型</th>
              <th className="py-2 px-3 text-left font-medium">方向</th>
              <th className="py-2 px-3 text-right font-medium">价格</th>
              <th className="py-2 px-3 text-right font-medium">日期</th>
            </tr>
          </thead>
          <tbody>
            {data.bsp_list.map((bsp) => (
              <tr key={bsp.idx} className="border-b border-gray-800/50 hover:bg-gray-800/30">
                <td className="py-2 px-3 text-gray-500">{bsp.idx}</td>
                <td className="py-2 px-3">
                  <Tag color="cyan" className="text-xs">{bsp.type}</Tag>
                </td>
                <td className="py-2 px-3">
                  <span className={bsp.is_buy ? 'text-green-400' : 'text-red-400'}>
                    {bsp.is_buy ? '买入' : '卖出'}
                  </span>
                </td>
                <td className="py-2 px-3 text-right font-mono text-gray-300">{bsp.price.toFixed(2)}</td>
                <td className="py-2 px-3 text-right text-gray-400">{bsp.date}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </Card>
  )
}

// ─── 中枢信息 ───
function ZhongshuTable({ data }: { data: ChanAnalysis }) {
  if (!data.zhongshu_list?.length) {
    return (
      <Card title="中枢明细" className="mt-4 rounded-xl border-gray-800 bg-gray-900/40" size="small">
        <div className="text-gray-500 py-6 text-center">暂无中枢</div>
      </Card>
    )
  }
  return (
    <Card
      title={`中枢明细（共 ${data.zhongshu_list.length} 个）`}
      className="mt-4 rounded-xl border-gray-800 bg-gray-900/40"
      size="small"
    >
      <div className="overflow-x-auto">
        <table className="w-full text-sm">
          <thead>
            <tr className="border-b border-gray-800 text-gray-400">
              <th className="py-2 px-3 text-left font-medium">#</th>
              <th className="py-2 px-3 text-right font-medium">中枢高</th>
              <th className="py-2 px-3 text-right font-medium">中枢低</th>
              <th className="py-2 px-3 text-center font-medium">中枢区间</th>
              <th className="py-2 px-3 text-right font-medium">笔数</th>
            </tr>
          </thead>
          <tbody>
            {data.zhongshu_list.map((zs) => (
              <tr key={zs.idx} className="border-b border-gray-800/50 hover:bg-gray-800/30">
                <td className="py-2 px-3 text-gray-500">{zs.idx}</td>
                <td className="py-2 px-3 text-right font-mono text-green-400">{zs.high.toFixed(2)}</td>
                <td className="py-2 px-3 text-right font-mono text-red-400">{zs.low.toFixed(2)}</td>
                <td className="py-2 px-3 text-center text-gray-400">[{zs.start_idx} → {zs.end_idx}]</td>
                <td className="py-2 px-3 text-right text-gray-300">{zs.bi_count} 笔</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </Card>
  )
}

// ─── 主页面 ───
export default function ChanAnalysisPage() {
  const [stockCode, setStockCode] = useState('')
  const [days, setDays] = useState(250)
  const [adjust, setAdjust] = useState('forward')
  const [currentCode, setCurrentCode] = useState('')

  const handleAnalyze = useCallback(() => {
    if (!stockCode.trim()) {
      message.warning('请输入股票代码')
      return
    }
    setCurrentCode(stockCode.trim())
  }, [stockCode])

  const handleKeyDown = (e: React.KeyboardEvent) => {
    if (e.key === 'Enter') handleAnalyze()
  }

  const {
    data: analysisData,
    isLoading,
    isError,
    error,
    refetch,
  } = useQuery({
    queryKey: ['chan-analysis', currentCode, days, adjust],
    queryFn: () =>
      fetchChanAnalysis(currentCode, {
        days: Number(days),
        adjust,
      }),
    enabled: !!currentCode,
    staleTime: 60000,
    retry: 1,
  })

  const hasData = analysisData?.klines?.length ? analysisData.klines.length > 0 : false

  return (
    <div className="chan-analysis-page flex flex-col h-full" style={{ minHeight: 'calc(100vh - 16px)' }}>
      {/* ─── 顶部搜索栏 ─── */}
      <div className="px-6 py-4 border-b border-gray-800 flex-shrink-0">
        <Title level={4} className="!mb-2 !text-white">
          缠论分析
        </Title>
        <Text className="text-gray-500 text-sm block mb-4">
          基于缠论理论自动识别笔、中枢、买卖点 — 数据通过新浪/东方财富等数据源实时获取
        </Text>

        <Space className="!flex-wrap" wrap>
          <Input
            placeholder="输入股票代码，如 600519 或 601000"
            value={stockCode}
            onChange={(e) => setStockCode(e.target.value)}
            onKeyDown={handleKeyDown}
            size="large"
            prefix={<SearchOutlined className="text-gray-500" />}
            className="!flex-1 min-w-[240px]"
            allowClear
          />
          <Select value={days} onChange={setDays} size="large" className="!w-[120px]">
            <Option value={120}>120 天</Option>
            <Option value={250}>250 天</Option>
            <Option value={500}>500 天</Option>
            <Option value={1000}>1000 天</Option>
          </Select>
          <Button
            type="primary"
            size="large"
            icon={<SearchOutlined />}
            onClick={handleAnalyze}
            loading={isLoading}
            className="!bg-blue-600 hover:!bg-blue-500"
          >
            分析
          </Button>
          {hasData && (
            <Button
              size="large"
              icon={<ReloadOutlined />}
              onClick={() => refetch()}
              className="!border-gray-700 !text-gray-400 hover:!text-white"
            >
              刷新
            </Button>
          )}
        </Space>
      </div>

      {/* ─── 内容区域 ─── */}
      <div className="flex-1 overflow-auto p-6">
        {currentCode ? (
          <>
            {/* 错误状态 */}
            {isError && (
              <div className="rounded-xl border border-red-900/50 bg-red-950/30 p-8 text-center">
                <div className="text-red-400 text-lg mb-2">数据获取失败</div>
                <Text className="text-gray-500 block mb-4">
                  {error?.message || '请检查股票代码是否正确'}
                </Text>
                <Button
                  type="primary"
                  size="large"
                  icon={<ReloadOutlined />}
                  onClick={() => refetch()}
                  className="!bg-blue-600 hover:!bg-blue-500"
                >
                  重试
                </Button>
              </div>
            )}

            {/* 加载状态 */}
            {isLoading && (
              <div className="rounded-xl border border-gray-800 bg-gray-900/60 p-12 text-center">
                <div className="text-gray-500 mb-2">正在分析 {currentCode}...</div>
                <Text className="text-gray-600 text-sm">从数据源获取 K 线并计算缠论结构</Text>
              </div>
            )}

            {/* 有数据 */}
            {hasData && (
              <div className="space-y-4">
                {/* 汇总卡片 */}
                <SummaryCard data={analysisData!} />

                {/* 通用行情组件，复权切换会同步刷新下方缠论明细 */}
                <StockQuoteChart
                  stockCode={currentCode}
                  days={Number(days)}
                  height={680}
                  defaultAdjust={adjust}
                  onAdjustChange={setAdjust}
                  chanData={analysisData}
                />

                {/* 中枢 + 买卖点 */}
                <div className="grid grid-cols-1 lg:grid-cols-2 gap-4">
                  {analysisData && <ZhongshuTable data={analysisData} />}
                  {analysisData && <BSPDetailTable data={analysisData!} />}
                </div>
              </div>
            )}
          </>
        ) : (
          /* 空状态 */
          <div className="flex items-center justify-center" style={{ minHeight: 200 }}>
            <div className="text-center">
              <div className="text-6xl mb-4">📈</div>
              <Title level={5} className="!text-gray-500">
                输入股票代码开始缠论分析
              </Title>
              <Text className="text-gray-600">
                支持自动从新浪、东方财富等数据源获取 K 线，并计算笔、中枢、买卖点
              </Text>
            </div>
          </div>
        )}
      </div>
    </div>
  )
}
