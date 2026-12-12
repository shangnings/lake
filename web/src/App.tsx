import React from 'react'
import { BrowserRouter, Routes, Route } from 'react-router-dom'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { ConfigProvider, theme as antdTheme } from 'antd'
import zhCN from 'antd/locale/zh_CN'
import { ThemeModeProvider, useThemeMode } from './theme/ThemeContext'
import Layout from './components/Layout'
import DashboardPage from './pages/DashboardPage'
import WatchlistPage from './pages/WatchlistPage'
import SectorsPage from './pages/SectorsPage'
import StocksPage from './pages/StocksPage'
import TasksPage from './pages/TasksPage'
import TaskDetailPage from './pages/TaskDetailPage'
import ResultsPage from './pages/ResultsPage'
import StrategiesPage from './pages/StrategiesPage'
import ProvidersPage from './pages/ProvidersPage'
import PositionPage from './pages/PositionPage'
import SimTradingPage from './pages/SimTradingPage'
import SimTradingDetailPage from './pages/SimTradingDetailPage'
import TradeTradingPage from './pages/TradeTradingPage'
import BacktestPage from './pages/BacktestPage'
import TradeTradingDetailPage from './pages/TradeTradingDetailPage'
import CalendarPage from './pages/CalendarPage'
import ChanAnalysisPage from './pages/ChanAnalysisPage'
import ChanDebugPage from './pages/ChanDebugPage'

const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      retry: 2,
      staleTime: 30000,
      refetchOnWindowFocus: false,
    },
  },
})

export default function App() {
  return (
    <ThemeModeProvider>
      <ThemedApp />
    </ThemeModeProvider>
  )
}

function ThemedApp() {
  const { mode } = useThemeMode()
  const dark = mode === 'dark'

  return (
    <ConfigProvider
      locale={zhCN}
      theme={{
        algorithm: dark ? antdTheme.darkAlgorithm : antdTheme.defaultAlgorithm,
        token: {
          colorPrimary: '#2f81f7',
          colorInfo: '#2f81f7',
          colorBgBase: dark ? '#080d16' : '#f4f7fb',
          colorTextBase: dark ? '#dbe7f5' : '#172033',
          borderRadius: 8,
          fontFamily: "-apple-system, BlinkMacSystemFont, 'Segoe UI', 'PingFang SC', 'Microsoft YaHei', sans-serif",
        },
        components: {
          Layout: {
            bodyBg: dark ? '#080d16' : '#f4f7fb',
            headerBg: dark ? '#0b1320' : '#ffffff',
          },
          Card: {
            colorBgContainer: dark ? '#101a29' : '#ffffff',
          },
          Table: {
            colorBgContainer: dark ? '#101a29' : '#ffffff',
          },
        },
      }}
    >
      <QueryClientProvider client={queryClient}>
        <BrowserRouter>
          <Routes>
            <Route path="/" element={<Layout />}>
              <Route index element={<DashboardPage />} />
              <Route path="watchlist" element={<WatchlistPage />} />
              <Route path="sectors" element={<SectorsPage />} />
              <Route path="stocks" element={<StocksPage />} />
              <Route path="tasks" element={<TasksPage />} />
              <Route path="tasks/:id" element={<TaskDetailPage />} />
              <Route path="results" element={<ResultsPage />} />
              <Route path="strategies" element={<StrategiesPage />} />
              <Route path="providers" element={<ProvidersPage />} />
              <Route path="positions" element={<PositionPage />} />
              <Route path="sim/:id" element={<SimTradingDetailPage />} />
              <Route path="sim" element={<SimTradingPage />} />
              <Route path="trade-center/:id" element={<TradeTradingDetailPage />} />
              <Route path="trade-center" element={<TradeTradingPage />} />
              <Route path="backtest" element={<BacktestPage />} />
              <Route path="calendar" element={<CalendarPage />} />
              <Route path="chan" element={<ChanAnalysisPage />} />
              <Route path="chan-debug" element={<ChanDebugPage />} />
            </Route>
          </Routes>
        </BrowserRouter>
      </QueryClientProvider>
    </ConfigProvider>
  )
}
