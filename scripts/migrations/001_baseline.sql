# Lake schema 初始化脚本
# 执行前需先创建并选择目标数据库

-- 板块表
CREATE TABLE IF NOT EXISTS `sector` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '板块 ID',
    `name` VARCHAR(100) NOT NULL COMMENT '板块名称',
    `code` VARCHAR(50) NOT NULL COMMENT '板块编码',
    `type` VARCHAR(20) NOT NULL DEFAULT 'industry' COMMENT '板块类型',
    `status` VARCHAR(10) NOT NULL DEFAULT 'active' COMMENT '状态',
    `description` VARCHAR(500) DEFAULT NULL COMMENT '板块描述',
    `parent_id` BIGINT UNSIGNED DEFAULT 0 COMMENT '父板块 ID',
    `sort_order` INT DEFAULT 0 COMMENT '排序序号',
    `created_at` TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `updated_at` TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_code` (`code`),
    KEY `idx_type` (`type`),
    KEY `idx_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='板块表';

-- 股票表
CREATE TABLE IF NOT EXISTS `stock` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '股票 ID',
    `code` VARCHAR(20) NOT NULL COMMENT '交易所内代码',
    `full_code` VARCHAR(30) DEFAULT NULL COMMENT '完整代码（带交易所后缀）',
    `name` VARCHAR(100) NOT NULL COMMENT '股票名称',
    `name_en` VARCHAR(200) DEFAULT NULL COMMENT '英文名（A股）',
    `region` VARCHAR(10) DEFAULT NULL COMMENT '所属地区 CN/US/HK',
    `instrument_type` VARCHAR(20) DEFAULT 'stock' COMMENT '标的类型 stock/etf/index/bond/fund',
    `sector_id` BIGINT UNSIGNED DEFAULT NULL COMMENT '所属板块 ID',
    `listing_date` DATE DEFAULT NULL COMMENT '上市日期',
    `status` VARCHAR(10) NOT NULL DEFAULT 'active' COMMENT '状态',
    `market` VARCHAR(10) DEFAULT NULL COMMENT '交易所 SH/SZ/BJ/US/HK',
    `industry` VARCHAR(100) DEFAULT NULL COMMENT '所属行业',
    `float_shares` DECIMAL(20,2) DEFAULT NULL COMMENT '流通股本（股）',
    `total_shares` DECIMAL(20,2) DEFAULT NULL COMMENT '总股本（股）',
    `tick_size` DECIMAL(10,4) DEFAULT NULL COMMENT '最小变动价位',
    `description` VARCHAR(500) DEFAULT NULL COMMENT '股票描述',
    `created_at` TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `updated_at` TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_code` (`code`),
    KEY `idx_full_code` (`full_code`),
    KEY `idx_region` (`region`),
    KEY `idx_instrument_type` (`instrument_type`),
    KEY `idx_sector_id` (`sector_id`),
    KEY `idx_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='股票表';

-- 任务表
CREATE TABLE IF NOT EXISTS `task` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '任务 ID',
    `name` VARCHAR(100) NOT NULL COMMENT '任务名称',
    `description` VARCHAR(500) DEFAULT NULL COMMENT '任务描述',
    `strategy_id` VARCHAR(50) NOT NULL COMMENT '策略 ID',
    `strategy_name` VARCHAR(100) DEFAULT NULL COMMENT '策略名称',
    `sector_id` BIGINT UNSIGNED DEFAULT NULL COMMENT '所属板块 ID（可空）',
    `period_type` VARCHAR(20) NOT NULL DEFAULT 'day' COMMENT '周期类型',
    `period_value` INT DEFAULT 1 COMMENT '周期值',
    `at_hour` INT DEFAULT 9 COMMENT '执行小时',
    `at_minute` INT DEFAULT 0 COMMENT '执行分钟',
    `kline_level` VARCHAR(20) DEFAULT 'day' COMMENT 'K线周期',
    `stock_scope` VARCHAR(20) DEFAULT 'all' COMMENT '股票范围 all/targets',
    `exchange_filter` VARCHAR(100) DEFAULT NULL COMMENT '交易所过滤 SH,SZ',
    `target_stocks` TEXT DEFAULT NULL COMMENT '目标股票 JSON 列表',
    `strategy_config` TEXT DEFAULT NULL COMMENT '策略配置 JSON',
    `status` VARCHAR(10) NOT NULL DEFAULT 'pending' COMMENT '任务状态',
    `is_enabled` TINYINT(1) NOT NULL DEFAULT 1 COMMENT '是否启用',
    `retry_count` INT DEFAULT 0 COMMENT '重试次数',
    `max_retries` INT DEFAULT 3 COMMENT '最大重试次数',
    `duration_seconds` INT DEFAULT 0 COMMENT '执行耗时（秒）',
    `result_count` INT DEFAULT 0 COMMENT '结果数量',
    `last_executed_at` TIMESTAMP NULL DEFAULT NULL COMMENT '最后执行时间',
    `next_executed_at` TIMESTAMP NULL DEFAULT NULL COMMENT '下次执行时间',
    `error_message` TEXT DEFAULT NULL COMMENT '错误信息',
    `created_by` VARCHAR(50) DEFAULT 'system' COMMENT '创建者',
    `created_at` TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `updated_at` TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    KEY `idx_status` (`status`),
    KEY `idx_is_enabled` (`is_enabled`),
    KEY `idx_next_execution` (`next_executed_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='任务表';

-- 任务结果表
CREATE TABLE IF NOT EXISTS `task_result` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '结果 ID',
    `task_id` BIGINT UNSIGNED NOT NULL COMMENT '任务 ID',
    `stock_code` VARCHAR(20) NOT NULL COMMENT '股票代码',
    `full_code` VARCHAR(30) DEFAULT NULL COMMENT '完整代码（带交易所后缀）',
    `stock_name` VARCHAR(100) NOT NULL COMMENT '股票名称',
    `strategy_name` VARCHAR(50) DEFAULT NULL COMMENT '触发策略名称',
    `calculation_result` TEXT NOT NULL COMMENT '计算结果（JSON 格式的策略指标）',
    `period_match` VARCHAR(100) DEFAULT NULL COMMENT '符合周期',
    `score` DECIMAL(10,4) DEFAULT 0.0000 COMMENT '匹配度',
    `match_time` TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '匹配时间',
    `created_at` TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    KEY `idx_task_id` (`task_id`),
    KEY `idx_stock_code` (`stock_code`),
    KEY `idx_strategy_name` (`strategy_name`),
    KEY `idx_match_time` (`match_time`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='任务结果表';

-- 策略配置表
CREATE TABLE IF NOT EXISTS `strategy` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '策略 ID',
    `code` VARCHAR(50) NOT NULL COMMENT '策略编码',
    `name` VARCHAR(100) NOT NULL COMMENT '策略名称',
    `version` VARCHAR(20) DEFAULT '1.0' COMMENT '版本号',
    `description` VARCHAR(500) DEFAULT NULL COMMENT '策略描述',
    `config_json` TEXT DEFAULT NULL COMMENT '策略参数配置 JSON',
    `formula` TEXT DEFAULT NULL COMMENT '同花顺公式（只读参考，不参与执行）',
    `is_active` TINYINT(1) NOT NULL DEFAULT 1 COMMENT '是否启用',
    `creator` VARCHAR(50) DEFAULT NULL COMMENT '创建者',
    `created_at` TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `updated_at` TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_code` (`code`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='策略配置表';

-- 插入默认策略及同花顺参考公式
INSERT INTO `strategy` (`code`,`name`,`version`,`description`,`config_json`,`formula`,`is_active`) VALUES
('momentum', '趋势策略', '1.0', '连续上涨趋势选股', '{}', '{趋势策略：至少连续3日收盘上涨，20日线向上且当日量能高于5日均量}
MA20:=MA(C,20);
XG: COUNT(C>REF(C,1),3)=3
    AND MA20>REF(MA20,5)
    AND V>MA(V,5);
', 1),
('breakout', '突破策略', '1.0', '均线突破选股', '{}', '{突破策略：收盘突破20日线2%以上，突破前连续3日位于20日线下，当日放量}
MA20:=MA(C,20);
XG: C>MA20*1.02
    AND REF(C,1)<REF(MA20,1)
    AND REF(C,2)<REF(MA20,2)
    AND REF(C,3)<REF(MA20,3)
    AND V>1.2*MA(V,5);
', 1),
('reversal', '反转策略', '1.0', 'RSI超卖反转选股', '{}', '{反转策略：14日RSI低于30，连续3日下跌后当日收阳}
LC:=REF(C,1);
RSI14:=IF(SMA(ABS(C-LC),14,1)>0,
          SMA(MAX(C-LC,0),14,1)/SMA(ABS(C-LC),14,1)*100,
          50);
XG: RSI14<30
    AND COUNT(C<REF(C,1),3)=3
    AND C>O;
', 1),
('shadow_line', '长下影线', '1.0', '长下影线形态选股', '{"min_shadow_ratio":0.5,"max_upper_shadow_ratio":0.3,"max_body_ratio":0.5}', '{长下影线：当前K线下影线占比>=50%，上影线<=30%，实体<=50%}
RANGE:=H-L;
XG: H>L
    AND (MIN(O,C)-L)/RANGE>=0.5
    AND (H-MAX(O,C))/RANGE<=0.3
    AND ABS(C-O)/RANGE<=0.5;
', 1),
('golden_needle', '金针探底', '1.0', '金针探底形态选股', '{"min_shadow_to_body_ratio":0.8,"max_body_ratio":0.2,"volume_ratio":1.5,"lookback_days":9}', '{金针探底：下影线至少为实体0.8倍，实体<=K线20%，创9日新低且放量}
BODY:=ABS(C-O);
RANGE:=H-L;
SHADOW_RATIO:=IF(BODY>0,(MIN(O,C)-L)/BODY,0);
XG: BODY>0 AND RANGE>0
    AND SHADOW_RATIO>=0.8
    AND BODY/RANGE<=0.2
    AND L<=LLV(REF(L,1),9)
    AND V>=1.5*MA(REF(V,1),5);
', 1),
('macd_divergence', 'MACD底背离', '1.0', 'MACD底背离选股', '{"fast_period":12,"slow_period":26,"signal_period":9,"lookback_days":10,"min_divergence_strength":0.01}', '{MACD底背离：价格低于10日前低点，DIF高于10日前且仍为负值}
DIF:=EMA(C,12)-EMA(C,26);
DEA:=EMA(DIF,9);
XG: ABS(REF(DIF,10))>0
    AND L<REF(L,10)
    AND DIF>REF(DIF,10)
    AND DIF<0
    AND (DIF-REF(DIF,10))/ABS(REF(DIF,10))>=0.01;
', 1),
('simple_volume_spike', '放量检测', '1.0', '成交量放大选股', '{"volume_ratio":1.2}', '{放量检测：当日成交量相对前一日放大，满足实体占比与量比阈值组合}
RANGE:=H-L;
BODY_RATIO:=IF(RANGE>0,ABS(C-O)/RANGE,0);
XG: REF(V,1)>0
    AND BODY_RATIO>0
    AND V/REF(V,1)>=BODY_RATIO*1.2;
', 1)
ON DUPLICATE KEY UPDATE
    `formula` = VALUES(`formula`);

-- 自选股票表
CREATE TABLE IF NOT EXISTS `watchlist` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '自选 ID',
    `user_id` VARCHAR(50) NOT NULL DEFAULT 'default' COMMENT '用户 ID',
    `stock_code` VARCHAR(20) NOT NULL COMMENT '股票代码',
    `full_code` VARCHAR(30) DEFAULT NULL COMMENT '完整代码（带交易所后缀）',
    `stock_name` VARCHAR(100) NOT NULL COMMENT '股票名称',
    `sector_name` VARCHAR(100) DEFAULT '' COMMENT '板块名称',
    `added_at` TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '添加时间',
    `created_at` TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_user_stock` (`user_id`, `stock_code`),
    KEY `idx_user_id` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='自选股票表';

-- 财经日历事件表
CREATE TABLE IF NOT EXISTS `calendar_event` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    `start_date` DATETIME NOT NULL COMMENT '事件开始时间',
    `end_date` DATETIME NOT NULL COMMENT '事件结束时间',
    `event_code` VARCHAR(100) NOT NULL COMMENT '事件编码',
    `event_name` VARCHAR(500) NOT NULL COMMENT '事件名称',
    `event_type` VARCHAR(50) DEFAULT NULL COMMENT '事件类型',
    `content` TEXT DEFAULT NULL COMMENT '事件详情',
    `sponsor_name` VARCHAR(500) DEFAULT NULL COMMENT '主办方',
    `city` VARCHAR(100) DEFAULT NULL COMMENT '城市或地区',
    `created_at` TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `updated_at` TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_calendar_event_code` (`event_code`),
    KEY `idx_calendar_start_date` (`start_date`),
    KEY `idx_calendar_end_date` (`end_date`),
    KEY `idx_calendar_event_type` (`event_type`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='财经日历事件表';

-- 数据源提供者配置表
CREATE TABLE IF NOT EXISTS `provider` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '提供者 ID',
    `name` VARCHAR(50) NOT NULL COMMENT '提供者名称（tickflow/snowball/akshare）',
    `label` VARCHAR(100) NOT NULL COMMENT '显示名称',
    `is_active` TINYINT(1) NOT NULL DEFAULT 0 COMMENT '是否启用',
    `config` TEXT DEFAULT NULL COMMENT 'JSON 配置',
    `created_at` TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `updated_at` TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_name` (`name`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='数据源提供者配置表';

-- 插入默认数据源提供者
INSERT INTO `provider` (`name`, `label`, `is_active`, `config`) VALUES
    ('tickflow', 'TickFlow', 0, '{"api_key": null}'),
    ('snowball', '雪球', 0, '{"token": "xq_a_token=xxx;u=xxx"}'),
    ('akshare', 'AKShare', 0, '{}')
ON DUPLICATE KEY UPDATE
    `label` = VALUES(`label`);
