# Trading Strategy Detection Tool

A 股 K 线形态检测工具，支持多种策略和数据提供者。

## 功能特性

- **多策略支持**: 长下影线、MACD 底背离、金针探底、放量等形态检测
- **多数据源**: 支持 TickFlow、Snowball、Akshare 等数据提供者
- **并行检测**: 支持多线程并行检测，提升检测速度
- **配置化**: 所有策略参数可通过配置文件调整
- **回测功能**: 支持策略回测和收益统计
- **结果导出**: 支持 JSON 和 Excel 格式导出

## 快速开始

### 安装依赖

```bash
pip install pandas numpy openpyxl akshare
```

### 基本用法

```bash
# 运行形态检测
python stocks_detector.py

# 指定策略
python stocks_detector.py -s shadow_line,macd_divergence

# 指定交易所
python stocks_detector.py -e SH,SZ

# 多线程检测
python stocks_detector.py -w 3

# 查看可用策略
python stocks_detector.py -l
```

#### stock_loader_db.py 使用方式

- 从 TickFlow 全量刷新（含所有元数据字段）
python3 stock_loader_db.py --action refresh
- 增量更新（ON DUPLICATE KEY UPDATE）
python3 stock_loader_db.py --action update
- 保存元数据到 JSON（供离线使用）
python3 stock_loader_db.py --action save
- 从 JSON 导入
python3 stock_loader_db.py --action json --json stocks_all_instruments.json
- 查看数据库统计
python3 stock_loader_db.py --action stats

### 回测

```bash
# 运行回测
python backtest.py

# 指定股票
python backtest.py -s 600000.SH -n 浦发银行

# 指定策略
python backtest.py -S golden_needle
```

## 策略列表

| 策略名 | 描述 | 配置参数 |
|--------|------|----------|
| shadow_line | 长下影线 + 放量形态 | min_shadow_ratio, max_upper_shadow_ratio, max_body_ratio, volume_ratio |
| macd_divergence | MACD 底背离形态 | fast_period, slow_period, signal_period, lookback_days |
| golden_needle | 金针探底形态 | min_shadow_to_body_ratio, max_body_ratio, volume_ratio |
| simple_volume_spike | 简单放量策略 | volume_ratio |

## 配置说明

编辑 `config.json` 配置：

```json
{
  "providers": {
    "tickflow": {"api_key": null},
    "snowball": {"token": "your_token"}
  },
  "detector": {
    "target_stocks": ["600000.SH"],
    "poll_all": false,
    "kline_level": "day",
    "strategies": {
      "shadow_line": {
        "enabled": true,
        "shadow_ratio": 0.5
      }
    }
  },
  "backtest": {
    "provider": "snowball",
    "total_days": 100,
    "hold_days": 5
  }
}
```

## 项目结构

```
trading/
├── stocks_detector.py    # 形态检测主程序
├── backtest.py           # 回测程序
├── stocks_loader.py      # 股票列表加载
├── config.py             # 配置管理
├── utils.py              # 工具函数
├── strategies/           # 策略模块
│   ├── base.py          # 策略基类
│   ├── shadow_line.py   # 长下影线策略
│   ├── macd_divergence.py # MACD 底背离策略
│   └── golden_needle.py # 金针探底策略
├── provider/            # 数据提供者模块
│   ├── base.py         # 提供者基类
│   ├── tickflow_provider.py
│   ├── snowball_provider.py
│   └── akshare_provider.py
├── tests/              # 单元测试
│   └── test_strategies.py
└── config.json         # 配置文件
```

## 运行测试

```bash
python -m pytest tests/ -v
```

## 输出说明

检测结果保存在 `result/` 目录，文件名格式：`策略名_周期_时间戳.json/xlsx`

包含字段：
- 基本信息：code, name, date
- 价格数据：open, high, low, close, volume
- 策略指标：根据策略不同包含相应指标

## 注意事项

1. 首次运行需要先加载股票列表：`python stocks_loader.py`
2. 雪球数据提供者需要配置 token
3. 多线程检测时建议线程数不超过 5
