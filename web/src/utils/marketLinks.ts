import type { Platform } from '../types'

function splitStockCode(stockCode: string): { ticker: string; suffix: string } {
  const [ticker, suffix = ''] = stockCode.trim().toUpperCase().split('.')
  return { ticker, suffix }
}

export function getPlatformUrl(platform: Platform, stockCode: string): string {
  const { ticker, suffix } = splitStockCode(stockCode)

  if (platform === 'tonghuashun') {
    return `https://stockpage.10jqka.com.cn/${ticker}/`
  }
  if (platform === 'xueqiu') {
    const market = suffix || (ticker.startsWith('6') ? 'SH' : ticker.startsWith('8') || ticker.startsWith('4') || ticker.startsWith('9') ? 'BJ' : 'SZ')
    return `https://xueqiu.com/S/${market}${ticker}`
  }

  const market = suffix || (ticker.startsWith('6') ? 'SH' : ticker.startsWith('8') || ticker.startsWith('4') || ticker.startsWith('9') ? 'BJ' : 'SZ')
  return `https://quote.eastmoney.com/${market.toLowerCase()}${ticker}.html`
}
