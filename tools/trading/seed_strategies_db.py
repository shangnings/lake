"""
策略配置分析 & 数据库写入工具

分析 strategies/ 下所有策略的配置参数（参数名、默认值、范围、描述），
读取 config.json 中的用户配置作为覆盖，合并后写入 strategy 表。
"""

import sys
import os
import json
from typing import Dict, List, Optional, Any

import pymysql

script_dir = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, script_dir)
os.chdir(script_dir)

from config import load_config


DB_CONFIG = {
    "host": os.getenv("DB_HOST", "localhost"),
    "port": int(os.getenv("DB_PORT", "3306")),
    "user": os.getenv("DB_USER", "root"),
    "password": os.getenv("DB_PASSWORD", "change-me"),
    "database": os.getenv("DB_NAME", "stock_system"),
    "charset": "utf8mb4",
}


# ── 全量策略元数据定义 ──────────────────────────────────
# 从各 strategy/*.py 的 __init__ 和 validate_config 中提取

STRATEGY_DEFINITIONS = [
    {
        "code": "shadow_line",
        "name": "长下影线",
        "version": "1.0",
        "description": "检测长下影线形态：下影线比例 >= min_shadow_ratio，"
                       "上影线比例 <= max_upper_shadow_ratio，实体比例 <= max_body_ratio",
        "required_count": 2,
        "params": {
            "min_shadow_ratio": {
                "default": 0.5,
                "type": "float",
                "range": "(0, 1]",
                "description": "下影线/总高度 最小比例",
            },
            "max_upper_shadow_ratio": {
                "default": 0.3,
                "type": "float",
                "range": "(0, 1]",
                "description": "上影线/总高度 最大比例",
            },
            "max_body_ratio": {
                "default": 0.5,
                "type": "float",
                "range": "(0, 1]",
                "description": "实体/总高度 最大比例",
            },
        },
    },
    {
        "code": "simple_volume_spike",
        "name": "放量检测",
        "version": "1.0",
        "description": "检测成交量放大：当前成交量/前一周期成交量 >= 实体比例 * volume_ratio",
        "required_count": 2,
        "params": {
            "volume_ratio": {
                "default": 1.2,
                "type": "float",
                "range": "> 0",
                "description": "放量阈值倍数",
            },
        },
    },
    {
        "code": "golden_needle",
        "name": "金针探底",
        "version": "1.0",
        "description": "检测金针探底形态：下影线/实体 >= min_shadow_to_body_ratio，"
                       "小实体 + 创新低 + 成交量放大确认",
        "required_count": "max(volume_ma_days + lookback_days + 10, 20)",
        "params": {
            "min_shadow_to_body_ratio": {
                "default": 0.8,
                "type": "float",
                "range": "> 0",
                "description": "下影线/实体 最小比例",
            },
            "max_body_ratio": {
                "default": 0.2,
                "type": "float",
                "range": "(0, 1]",
                "description": "实体/K线总高度 最大比例",
            },
            "volume_ratio": {
                "default": 1.5,
                "type": "float",
                "range": "> 0",
                "description": "放量倍数（相对均量）",
            },
            "volume_ma_days": {
                "default": 5,
                "type": "int",
                "range": ">= 1",
                "description": "成交量均线周期",
            },
            "lookback_days": {
                "default": 9,
                "type": "int",
                "range": ">= 1",
                "description": "创新低回看天数",
            },
        },
    },
    {
        "code": "macd_divergence",
        "name": "MACD 底背离",
        "version": "1.0",
        "description": "检测 MACD 底背离：价格新低但 DIF 未创新低 + DIF 在零轴下方，"
                       "可选金叉/成交量确认",
        "required_count": "slow_period + lookback_days + volume_ma_days + 10",
        "params": {
            "fast_period": {
                "default": 12,
                "type": "int",
                "range": ">= 1",
                "description": "MACD 快线周期",
            },
            "slow_period": {
                "default": 26,
                "type": "int",
                "range": "> fast_period",
                "description": "MACD 慢线周期",
            },
            "signal_period": {
                "default": 9,
                "type": "int",
                "range": ">= 1",
                "description": "MACD 信号线周期",
            },
            "lookback_days": {
                "default": 10,
                "type": "int",
                "range": ">= 5",
                "description": "回看天数，查找价格低点",
            },
            "require_golden_cross": {
                "default": False,
                "type": "bool",
                "range": "true/false",
                "description": "是否要求 DIF 上穿 DEA",
            },
            "require_volume_spike": {
                "default": False,
                "type": "bool",
                "range": "true/false",
                "description": "是否要求成交量放大确认",
            },
            "volume_ratio_threshold": {
                "default": 1.5,
                "type": "float",
                "range": "> 0",
                "description": "放量倍数阈值（启用 require_volume_spike 时生效）",
            },
            "volume_ma_days": {
                "default": 5,
                "type": "int",
                "range": ">= 1",
                "description": "成交量均线周期",
            },
            "min_divergence_strength": {
                "default": 0.01,
                "type": "float",
                "range": "> 0",
                "description": "最小背离强度（(current_dif - past_dif) / |past_dif|）",
            },
        },
    },
]


def build_config_json(definition: dict, overrides: Optional[dict]) -> str:
    """合并默认参数与用户覆盖，生成完整配置 JSON

    Args:
        definition: 策略定义（含 params 默认值）
        overrides: 用户 JSON 配置中的覆盖值

    Returns:
        JSON 字符串
    """
    config = {}
    for key, meta in definition["params"].items():
        if overrides and key in overrides:
            config[key] = overrides[key]
        else:
            config[key] = meta["default"]
    return json.dumps(config, ensure_ascii=False)


def seed_strategies(config_path: str = "config.json") -> int:
    """分析所有策略并写入 strategy 表

    流程：
    1. 读取 config.json 中的策略覆盖配置
    2. 合并默认参数 → 完整 config_json
    3. 写入 strategy 表（ON DUPLICATE KEY UPDATE）

    Returns:
        int: 写入/更新的策略数
    """
    user_config = load_config(config_path)
    user_strategies = user_config.get("detector", {}).get("strategies", {})

    conn = pymysql.connect(**DB_CONFIG)
    try:
        with conn.cursor() as cursor:
            count = 0
            for definition in STRATEGY_DEFINITIONS:
                code = definition["code"]

                # 合并用户配置（可能有 enabled 等控制字段）
                user_override = user_strategies.get(code, {})
                is_active = True
                if isinstance(user_override, dict):
                    is_active = user_override.pop("enabled", True)

                config_json = build_config_json(definition, user_override)

                # 同时存储 param_schema 供前端展示
                full_json = json.dumps(
                    {
                        "config": json.loads(config_json),
                        "schema": definition["params"],
                    },
                    ensure_ascii=False,
                )

                cursor.execute(
                    "INSERT INTO strategy (code, name, version, description, config_json, is_active, creator) "
                    "VALUES (%s, %s, %s, %s, %s, %s, %s) "
                    "ON DUPLICATE KEY UPDATE "
                    "name = VALUES(name), "
                    "version = VALUES(version), "
                    "description = VALUES(description), "
                    "config_json = VALUES(config_json), "
                    "is_active = VALUES(is_active)",
                    (
                        code,
                        definition["name"],
                        definition["version"],
                        definition["description"],
                        full_json,
                        is_active,
                        "system",
                    ),
                )
                count += 1
                print(f"  [{code:25s}] {definition['name']:12s} "
                      f"{'✅ 启用' if is_active else '⏸  停用'}  "
                      f"参数: {len(definition['params'])} 个")

            conn.commit()
            print(f"\n共 {count} 个策略已写入 strategy 表")
            return count
    finally:
        conn.close()


def print_analysis():
    """打印策略分析报告"""
    print("=" * 72)
    print("  策略分析报告")
    print("=" * 72)
    print()

    for definition in STRATEGY_DEFINITIONS:
        print(f"  [{definition['code']}]")
        print(f"  名称：{definition['name']}")
        print(f"  描述：{definition['description']}")
        print(f"  需要 K 线：{definition['required_count']}")
        print(f"  参数：")
        for key, meta in definition["params"].items():
            line = (
                f"    {key:32s}"
                f"  默认={str(meta['default']):>8s}"
                f"  范围={meta['range']:>12s}"
                f"  {meta['description']}"
            )
            print(line)
        print()


def main():
    import argparse

    parser = argparse.ArgumentParser(
        description="策略配置分析 & 数据库写入工具"
    )
    parser.add_argument(
        "--config", default="config.json", help="config.json 路径"
    )
    parser.add_argument(
        "--dry-run",
        action="store_true",
        help="仅打印分析报告，不写入数据库",
    )
    args = parser.parse_args()

    print_analysis()

    if not args.dry_run:
        conn = pymysql.connect(**DB_CONFIG)
        try:
            with conn.cursor() as cursor:
                cursor.execute("SELECT COUNT(*) FROM strategy")
                before = cursor.fetchone()[0]
        finally:
            conn.close()

        print(f"数据库中已有 {before} 条策略记录\n")

        seed_strategies(args.config)
    else:
        print("--dry-run 模式，未写入数据库")


if __name__ == "__main__":
    main()
