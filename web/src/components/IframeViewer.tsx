import React from 'react'
import type { Platform } from '../types'
import { getPlatformUrl } from '../utils/marketLinks'

interface Props {
  stockCode: string
  platform: Platform
}

export default function IframeViewer({ stockCode, platform }: Props) {
  return (
    <div
      style={{
        flex: 1,
        display: 'flex',
        flexDirection: 'column',
        background: 'var(--app-surface)',
        borderRadius: 8,
        overflow: 'hidden',
        margin: 12,
      }}
    >
      {/* 提示 + 跳转 */}
      <div
        style={{
          flex: 1,
          display: 'flex',
          flexDirection: 'column',
          alignItems: 'center',
          justifyContent: 'center',
          gap: 16,
          padding: 24,
          color: 'var(--app-muted)',
        }}
      >
        <div style={{ fontSize: 48, opacity: 0.3 }}>🔗</div>
        <div style={{ fontSize: 16, fontWeight: 500, color: 'var(--app-text)' }}>
          {platform === 'tonghuashun' && '同花顺'}
          {platform === 'eastmoney' && '东方财富'}
          {platform === 'xueqiu' && '雪球'}
          {' 行情页面'}
        </div>
        <div style={{ fontSize: 13, color: 'var(--app-muted)' }}>
          因第三方平台安全限制，无法在页面内嵌入
        </div>
        <a
          href={getPlatformUrl(platform, stockCode)}
          target="_blank"
          rel="noopener noreferrer"
          style={{
            display: 'inline-flex',
            alignItems: 'center',
            gap: 6,
            padding: '8px 24px',
            background: '#2f81f7',
            color: '#fff',
            borderRadius: 6,
            textDecoration: 'none',
            fontSize: 14,
            fontWeight: 500,
          }}
        >
          前往查看 →
        </a>
      </div>
    </div>
  )
}
