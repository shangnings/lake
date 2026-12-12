"""
股票列表加载工具 - 数据库版

功能：
1. 从 TickFlow SDK 获取全量标的元数据（含代码/名称/类型/股本/上市日期等）
2. 存入 MySQL stock 表
3. 支持全量刷新和增量更新
"""

import sys
import os
import time
from typing import Dict, List, Optional, Any

import pymysql
from pymysql.cursors import DictCursor

script_dir = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, script_dir)
os.chdir(script_dir)


DB_CONFIG = {
    "host": os.getenv("DB_HOST", "localhost"),
    "port": int(os.getenv("DB_PORT", "3306")),
    "user": os.getenv("DB_USER", "root"),
    "password": os.getenv("DB_PASSWORD", "change-me"),
    "database": os.getenv("DB_NAME", "stock_system"),
    "charset": "utf8mb4",
}

EXCHANGES = [
    ("SH", "上交所"),
    ("SZ", "深交所"),
    ("BJ", "北交所"),
    ("HK", "香港市场"),
]


def parse_date(val: Any) -> Optional[str]:
    """安全解析日期"""
    if val is None:
        return None
    s = str(val).strip()
    return s if s else None


def parse_number(val: Any) -> Optional[float]:
    """安全解析数值"""
    if val is None:
        return None
    try:
        return float(val)
    except (ValueError, TypeError):
        return None


def get_stock_type(ext: Any) -> str:
    """从 ext 字段中提取标的类型"""
    if ext is None:
        return "stock"
    if isinstance(ext, dict):
        return ext.get("type", "stock")
    return "stock"


class TickFlowLoader:
    """基于 TickFlow SDK 的股票元数据加载器"""

    def __init__(self, api_key: Optional[str] = None, db_config: Optional[Dict] = None):
        self.tf = self._init_tickflow(api_key)
        self.db_config = db_config or DB_CONFIG

    def _init_tickflow(self, api_key: Optional[str] = None):
        from tickflow import TickFlow

        if api_key:
            return TickFlow(api_key=api_key)
        return TickFlow.free()

    def _get_connection(self):
        return pymysql.connect(**self.db_config)

    def fetch_instruments(self) -> List[Dict]:
        """从 TickFlow 获取全量标的元数据

        Returns:
            list[dict]: 完整的 instrument 元数据列表
        """
        all_instruments: List[Dict] = []

        for exchange_code, exchange_name in EXCHANGES:
            try:
                instruments = self.tf.exchanges.get_instruments(
                    exchange_code, instrument_type="stock"
                )
                if not instruments:
                    print(f"  {exchange_name}：无股票数据")
                    continue

                all_instruments.extend(instruments)
                print(f"  {exchange_name}：{len(instruments)} 只")
            except Exception as e:
                print(f"  {exchange_name}获取失败：{e}")

        print(f"\n共获取 {len(all_instruments)} 只标的元数据")
        return all_instruments

    def _to_row(self, inst: Dict) -> tuple:
        """将 TickFlow instrument 对象转换为数据库行

        字段映射（对照 TickFlow API 响应）：
          symbol -> full_code     "600000.SH"
          code   -> code          "600000"
          name   -> name          "浦发银行"
          exchange -> market      "SH"
          region -> region        "CN"
          type   -> instrument_type "stock"
          ext.name_en         -> name_en
          ext.listing_date    -> listing_date
          ext.float_shares    -> float_shares
          ext.total_shares    -> total_shares
          ext.tick_size       -> tick_size
        """
        ext = inst.get("ext")
        listing_date = None
        if ext:
            lv = ext.get("listing_date") if isinstance(ext, dict) else None
            listing_date = parse_date(lv)

        return (
            inst.get("code", ""),
            inst.get("symbol", ""),
            inst.get("name", ""),
            parse_date(ext.get("name_en") if isinstance(ext, dict) else None),
            inst.get("region"),
            get_stock_type(ext),
            listing_date,
            "active",
            inst.get("exchange"),
            parse_number(ext.get("float_shares") if isinstance(ext, dict) else None),
            parse_number(ext.get("total_shares") if isinstance(ext, dict) else None),
            parse_number(ext.get("tick_size") if isinstance(ext, dict) else None),
        )

    def _insert_sql(self) -> str:
        return (
            "INSERT INTO stock "
            "(code, full_code, name, name_en, region, instrument_type, "
            " listing_date, status, market, float_shares, total_shares, tick_size) "
            "VALUES (%s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s)"
        )

    def _upsert_sql(self) -> str:
        return (
            "INSERT INTO stock "
            "(code, full_code, name, name_en, region, instrument_type, "
            " listing_date, status, market, float_shares, total_shares, tick_size) "
            "VALUES (%s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s) "
            "ON DUPLICATE KEY UPDATE "
            "full_code = VALUES(full_code), "
            "name = VALUES(name), "
            "name_en = VALUES(name_en), "
            "region = VALUES(region), "
            "instrument_type = VALUES(instrument_type), "
            "listing_date = VALUES(listing_date), "
            "market = VALUES(market), "
            "float_shares = VALUES(float_shares), "
            "total_shares = VALUES(total_shares), "
            "tick_size = VALUES(tick_size)"
        )

    def refresh(self) -> int:
        """全量刷新：清空 stock 表并重新导入

        Returns:
            int: 导入的股票数量
        """
        instruments = self.fetch_instruments()
        if not instruments:
            print("未获取到数据，跳过")
            return 0

        conn = self._get_connection()
        try:
            with conn.cursor() as cursor:
                cursor.execute("TRUNCATE TABLE stock")
            conn.commit()
            print("已清空 stock 表")

            rows = [self._to_row(inst) for inst in instruments]
            with conn.cursor() as cursor:
                cursor.executemany(self._insert_sql(), rows)
            conn.commit()
            print(f"成功导入 {len(rows)} 只股票")
            return len(rows)
        finally:
            conn.close()

    def incremental_update(self) -> int:
        """增量更新：逐条 upsert（存在则更新，不存在则插入）

        Returns:
            int: 更新/插入的股票数量
        """
        instruments = self.fetch_instruments()
        if not instruments:
            return 0

        conn = self._get_connection()
        try:
            rows = [self._to_row(inst) for inst in instruments]
            with conn.cursor() as cursor:
                cursor.executemany(self._upsert_sql(), rows)
            conn.commit()
            print(f"成功更新 {len(rows)} 只股票")
            return len(rows)
        finally:
            conn.close()

    def refresh_from_json(self, json_path: str = "stocks_all_instruments.json") -> int:
        """从本地 JSON 文件导入（离线可用，文件格式为完整 instrument 列表）

        Args:
            json_path: JSON 文件路径
        """
        import json

        if not os.path.exists(json_path):
            print(f"文件不存在：{json_path}")
            return 0

        with open(json_path, "r", encoding="utf-8") as f:
            instruments = json.load(f)

        if not instruments:
            print("文件为空")
            return 0

        print(f"从 {json_path} 加载 {len(instruments)} 只标的")

        conn = self._get_connection()
        try:
            with conn.cursor() as cursor:
                cursor.execute("TRUNCATE TABLE stock")
            conn.commit()

            rows = [self._to_row(inst) for inst in instruments]
            with conn.cursor() as cursor:
                cursor.executemany(self._insert_sql(), rows)
            conn.commit()
            print(f"成功导入 {len(rows)} 只股票")
            return len(rows)
        finally:
            conn.close()

    def save_to_json(self, json_path: str = "stocks_all_instruments.json") -> int:
        """将全量元数据保存为 JSON 文件（供离线使用）

        Args:
            json_path: 输出文件路径

        Returns:
            int: 保存的股票数量
        """
        import json

        instruments = self.fetch_instruments()
        if not instruments:
            return 0

        with open(json_path, "w", encoding="utf-8") as f:
            json.dump(instruments, f, ensure_ascii=False, indent=2)
        print(f"已保存到：{json_path}")
        return len(instruments)

    def show_stats(self) -> Dict:
        """显示数据库中股票统计信息

        Returns:
            dict: 统计信息
        """
        conn = self._get_connection()
        try:
            with conn.cursor(DictCursor) as cursor:
                cursor.execute(
                    "SELECT region, market, COUNT(*) AS cnt FROM stock "
                    "GROUP BY region, market ORDER BY region, market"
                )
                breakdown = cursor.fetchall()

                cursor.execute("SELECT instrument_type, COUNT(*) AS cnt FROM stock GROUP BY instrument_type")
                by_type = {r["instrument_type"] or "未知": r["cnt"] for r in cursor.fetchall()}

                cursor.execute("SELECT COUNT(*) AS total FROM stock")
                total = cursor.fetchone()["total"]

            print(f"\n📊 数据库股票统计：")
            print(f"   总数：{total}")
            print(f"   按类型：")
            for t, c in sorted(by_type.items(), key=lambda x: -x[1]):
                print(f"     {t}：{c}")
            print(f"   按市场：")
            for r in breakdown:
                print(f"     {r['region'] or '未知'}/{r['market'] or '未知'}：{r['cnt']}")
            return {"total": total, "by_type": by_type, "breakdown": breakdown}
        finally:
            conn.close()


def main():
    import argparse

    parser = argparse.ArgumentParser(description="股票元数据加载工具（TickFlow）")
    parser.add_argument(
        "--action",
        choices=["refresh", "update", "json", "save", "stats"],
        default="refresh",
        help="操作：refresh=全量刷新, update=增量更新, json=从JSON导入, save=保存JSON, stats=统计",
    )
    parser.add_argument("--json", default="stocks_all_instruments.json", help="JSON 文件路径")
    args = parser.parse_args()

    loader = TickFlowLoader()

    if args.action == "refresh":
        start = time.time()
        count = loader.refresh()
        if count:
            print(f"耗时：{time.time() - start:.1f}秒，速率：{count / (time.time() - start):.0f} 只/秒")
        loader.show_stats()

    elif args.action == "update":
        start = time.time()
        count = loader.incremental_update()
        if count:
            print(f"耗时：{time.time() - start:.1f}秒")

    elif args.action == "json":
        loader.refresh_from_json(args.json)
        loader.show_stats()

    elif args.action == "save":
        count = loader.save_to_json(args.json)

    elif args.action == "stats":
        loader.show_stats()


if __name__ == "__main__":
    main()
