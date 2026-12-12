"""
股票列表加载工具

功能：
1. 从数据提供者获取全部股票列表
2. 保存到 stocks_all.json 文件
"""

import sys
import os
import json

script_dir = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, script_dir)
os.chdir(script_dir)

from provider import get_provider


class StocksLoader:
    """股票列表加载器"""

    def __init__(self, api_key=None, provider_name="tickflow"):
        """初始化加载器

        Args:
            api_key: API Key
            provider_name: 数据提供者名称
        """
        provider_config = {"api_key": api_key} if api_key else {}
        self.provider = get_provider(provider_name, provider_config)
        self.stocks_all_path = "stocks_all.json"

    def get_all_stocks(self):
        """从数据提供者获取全部股票列表

        Returns:
            dict: 股票代码到名称的映射字典
        """
        print(f"从 {self.provider.get_name()} 获取股票列表...")
        stocks_dict = self.provider.get_all_stocks()

        for row in stocks_dict.items():  # 打印前5条示例
            print(row)
            exit(0)
        return stocks_dict

    def save_to_file(self, stocks_dict):
        """保存股票列表到文件

        Args:
            stocks_dict: 股票代码到名称的映射字典
        """
        with open(self.stocks_all_path, "w", encoding="utf-8") as f:
            json.dump(stocks_dict, f, ensure_ascii=False, indent=2)
        print(f"股票列表已保存到：{self.stocks_all_path}")

    def load_from_file(self):
        """从文件加载股票列表

        Returns:
            dict: 股票代码到名称的映射字典

        Raises:
            FileNotFoundError: 文件不存在或为空时抛出
        """
        if not os.path.exists(self.stocks_all_path):
            raise FileNotFoundError(f"股票列表文件不存在：{self.stocks_all_path}")

        try:
            with open(self.stocks_all_path, "r", encoding="utf-8") as f:
                stocks_dict = json.load(f)

            if not stocks_dict:
                raise ValueError(f"股票列表文件为空：{self.stocks_all_path}")

            print(f"从 {self.stocks_all_path} 加载 {len(stocks_dict)} 只股票")
            return stocks_dict
        except json.JSONDecodeError as e:
            raise ValueError(f"股票列表文件格式错误：{e}")

    def refresh(self):
        """刷新股票列表（清空文件并重新获取）"""
        print("刷新股票列表...")

        with open(self.stocks_all_path, "w", encoding="utf-8") as f:
            f.write("")
        print("已清空文件")

        stocks_dict = self.get_all_stocks()

        if not stocks_dict:
            print("获取股票列表失败")
            return False

        self.save_to_file(stocks_dict)
        return True


def main():
    """主函数 - 刷新股票列表"""
    loader = StocksLoader()
    loader.refresh()


if __name__ == "__main__":
    main()
