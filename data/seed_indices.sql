-- Lake 系统 - 核心 A 股指数初始化种子文件
-- 数据源: 同花顺 /api/meta/tickers/list?asset_type=a-share-index
-- 说明: 指数与股票共用 stock 表，通过 instrument_type=index 区分

INSERT INTO `stock` (`code`,`full_code`,`name`,`name_en`,`region`,`instrument_type`,`listing_date`,`status`,`market`,`industry`,`float_shares`,`total_shares`,`tick_size`,`description`) VALUES
('000001.SH', '000001.SH', '上证指数', NULL, 'CN', 'index', '1991-07-15', 'active', 'SH', '指数', NULL, NULL, NULL, '上海证券交易所综合指数'),
('000016.SH', '000016.SH', '上证50', NULL, 'CN', 'index', '2004-01-02', 'active', 'SH', '指数', NULL, NULL, NULL, '上海证券市场核心蓝筹指数'),
('000300.SH', '000300.SH', '沪深300', NULL, 'CN', 'index', '2005-04-08', 'active', 'SH', '指数', NULL, NULL, NULL, '沪深两市核心宽基指数'),
('000510.CSI', '000510.CSI', '中证A500', NULL, 'CN', 'index', '2024-09-23', 'active', 'CSI', '指数', NULL, NULL, NULL, '中证全市场行业均衡宽基指数'),
('000688.SH', '000688.SH', '科创50', NULL, 'CN', 'index', '2020-07-23', 'active', 'SH', '指数', NULL, NULL, NULL, '科创板核心宽基指数'),
('000852.SH', '000852.SH', '中证1000', NULL, 'CN', 'index', '2014-10-17', 'active', 'SH', '指数', NULL, NULL, NULL, '中小市值代表性宽基指数'),
('000905.SH', '000905.SH', '中证500', NULL, 'CN', 'index', '2007-01-15', 'active', 'SH', '指数', NULL, NULL, NULL, '中盘股代表性宽基指数'),
('399001.SZ', '399001.SZ', '深证成指', NULL, 'CN', 'index', '1995-01-23', 'active', 'SZ', '指数', NULL, NULL, NULL, '深圳证券交易所成份指数'),
('399005.SZ', '399005.SZ', '中小100', NULL, 'CN', 'index', '2006-01-24', 'active', 'SZ', '指数', NULL, NULL, NULL, '深圳中小板核心指数'),
('399006.SZ', '399006.SZ', '创业板指', NULL, 'CN', 'index', '2010-06-01', 'active', 'SZ', '指数', NULL, NULL, NULL, '创业板市场核心指数'),
('399330.SZ', '399330.SZ', '深证100', NULL, 'CN', 'index', '2006-01-24', 'active', 'SZ', '指数', NULL, NULL, NULL, '深圳市场核心蓝筹指数'),
('899050.BJ', '899050.BJ', '北证50', NULL, 'CN', 'index', '2022-11-21', 'active', 'BJ', '指数', NULL, NULL, NULL, '北京证券交易所核心宽基指数')
ON DUPLICATE KEY UPDATE
    `full_code` = VALUES(`full_code`),
    `name` = VALUES(`name`),
    `instrument_type` = VALUES(`instrument_type`),
    `listing_date` = VALUES(`listing_date`),
    `status` = VALUES(`status`),
    `market` = VALUES(`market`),
    `industry` = VALUES(`industry`),
    `description` = VALUES(`description`);
