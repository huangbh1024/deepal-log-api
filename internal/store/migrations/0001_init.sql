-- 0001_init.sql — deepal-log-api 初始表结构
-- 约定：所有金额为「分」的整数；所有 DATETIME 存 UTC；枚举字段存契约里的英文 code。

CREATE TABLE IF NOT EXISTS vehicles (
    id                       BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    name                     VARCHAR(64)     NOT NULL,
    model_name               VARCHAR(64)     NOT NULL DEFAULT '',
    powertrain               VARCHAR(32)     NOT NULL DEFAULT '',
    energy_type              VARCHAR(32)     NOT NULL DEFAULT '',
    plate                    VARCHAR(32)     NOT NULL DEFAULT '',
    online                   TINYINT(1)      NOT NULL DEFAULT 0,
    range_km                 INT             NOT NULL DEFAULT 0,
    battery_percent          INT             NOT NULL DEFAULT 0,
    mode_label               VARCHAR(64)     NOT NULL DEFAULT '',
    location                 VARCHAR(128)    NOT NULL DEFAULT '',
    maintenance_days_left    INT             NOT NULL DEFAULT 0,
    maintenance_km_left      INT             NOT NULL DEFAULT 0,
    battery_kwh              DOUBLE          NOT NULL DEFAULT 0,
    official_kwh_per_100km   DOUBLE          NOT NULL DEFAULT 0,
    reference_kwh_per_100km  DOUBLE          NOT NULL DEFAULT 0,
    tire_pressure_bar        DOUBLE          NOT NULL DEFAULT 0,
    next_maintenance_km      INT             NOT NULL DEFAULT 0,
    odometer_km              INT             NOT NULL DEFAULT 0,
    monthly_budget_cents     INT             NOT NULL DEFAULT 0,
    updated_at               DATETIME        NOT NULL,
    created_at               DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (id)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS owner_profiles (
    id                BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    vehicle_id        BIGINT UNSIGNED NOT NULL,
    name              VARCHAR(64)     NOT NULL,
    streak_days       INT             NOT NULL DEFAULT 0,
    saved_cents       INT             NOT NULL DEFAULT 0,
    carbon_reduced_kg INT             NOT NULL DEFAULT 0,
    PRIMARY KEY (id),
    UNIQUE KEY uk_owner_profiles_vehicle (vehicle_id)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS electricity_rates (
    id                   BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    vehicle_id           BIGINT UNSIGNED NOT NULL,
    kind                 VARCHAR(16)     NOT NULL,
    label                VARCHAR(64)     NOT NULL,
    price_cents_per_kwh  INT             NOT NULL,
    window_label         VARCHAR(64)     NOT NULL DEFAULT '',
    sort_order           INT             NOT NULL DEFAULT 0,
    PRIMARY KEY (id),
    KEY idx_electricity_rates_vehicle (vehicle_id, sort_order)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS preferences (
    vehicle_id                BIGINT UNSIGNED NOT NULL,
    auto_valley_recognition   TINYINT(1)      NOT NULL DEFAULT 1,
    high_price_alert          TINYINT(1)      NOT NULL DEFAULT 1,
    ocr_auto_classify         TINYINT(1)      NOT NULL DEFAULT 1,
    updated_at                DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (vehicle_id)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci;

-- 账单 / 花销流水，能源总览、账单页、统计（当月花费）都基于这张表。
CREATE TABLE IF NOT EXISTS records (
    id                       BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    vehicle_id               BIGINT UNSIGNED NOT NULL,
    type                     VARCHAR(16)     NOT NULL,
    bill_category            VARCHAR(16)     NOT NULL,
    expense_category         VARCHAR(24)     NOT NULL,
    kind                     VARCHAR(16)     NOT NULL,
    title                    VARCHAR(128)    NOT NULL,
    station                  VARCHAR(128)    NOT NULL DEFAULT '',
    occurred_at              DATETIME        NOT NULL,
    amount_cents             INT             NOT NULL,
    kwh                      DECIMAL(8, 2)   NOT NULL DEFAULT 0,
    unit_price_cents_per_kwh INT             NULL,
    odometer_km              INT             NULL,
    detail                   VARCHAR(64)     NULL,
    meta                     VARCHAR(191)    NULL,
    note                     VARCHAR(64)     NULL,
    badge                    VARCHAR(16)     NULL,
    source                   VARCHAR(16)     NOT NULL DEFAULT 'manual',
    created_at               DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    KEY idx_records_vehicle_occurred (vehicle_id, occurred_at),
    KEY idx_records_vehicle_expense (vehicle_id, expense_category)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci;

-- 每日行驶数据：首页「今日里程 / 今日电耗 / 本月里程 / 平均电耗」的来源。
CREATE TABLE IF NOT EXISTS driving_daily (
    id              BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    vehicle_id      BIGINT UNSIGNED NOT NULL,
    day             DATE            NOT NULL,
    distance_km     DECIMAL(6, 1)   NOT NULL DEFAULT 0,
    kwh_per_100km   DECIMAL(5, 2)   NOT NULL DEFAULT 0,
    PRIMARY KEY (id),
    UNIQUE KEY uk_driving_daily_vehicle_day (vehicle_id, day)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci;

-- 统计页的 4 个周期快照（切周期不发请求，一次返回全部）。
CREATE TABLE IF NOT EXISTS stats_snapshots (
    id                       BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    vehicle_id               BIGINT UNSIGNED NOT NULL,
    period                   VARCHAR(16)     NOT NULL,
    kwh_per_100km            DOUBLE          NOT NULL DEFAULT 0,
    wltp_achievement_percent DOUBLE          NOT NULL DEFAULT 0,
    better_than_percent      INT             NOT NULL DEFAULT 0,
    total_kwh                DOUBLE          NOT NULL DEFAULT 0,
    total_km                 INT             NOT NULL DEFAULT 0,
    regen_kwh                DOUBLE          NOT NULL DEFAULT 0,
    saved_cents              INT             NOT NULL DEFAULT 0,
    sort_order               INT             NOT NULL DEFAULT 0,
    PRIMARY KEY (id),
    UNIQUE KEY uk_stats_snapshots_vehicle_period (vehicle_id, period)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS stats_daily_points (
    id             BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    snapshot_id    BIGINT UNSIGNED NOT NULL,
    label          VARCHAR(8)      NOT NULL,
    kwh_per_100km  DOUBLE          NOT NULL DEFAULT 0,
    sort_order     INT             NOT NULL DEFAULT 0,
    PRIMARY KEY (id),
    KEY idx_stats_daily_points_snapshot (snapshot_id, sort_order)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS stats_splits (
    id           BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    snapshot_id  BIGINT UNSIGNED NOT NULL,
    kind         VARCHAR(16)     NOT NULL,
    label        VARCHAR(64)     NOT NULL,
    value        DOUBLE          NOT NULL DEFAULT 0,
    unit         VARCHAR(16)     NOT NULL,
    percent      INT             NOT NULL DEFAULT 0,
    sort_order   INT             NOT NULL DEFAULT 0,
    PRIMARY KEY (id),
    KEY idx_stats_splits_snapshot (snapshot_id, sort_order)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS stats_charging_items (
    id                    BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    snapshot_id           BIGINT UNSIGNED NOT NULL,
    kind                  VARCHAR(24)     NOT NULL,
    label                 VARCHAR(64)     NOT NULL,
    kwh                   DOUBLE          NOT NULL DEFAULT 0,
    price_cents_per_kwh   INT             NOT NULL DEFAULT 0,
    sort_order            INT             NOT NULL DEFAULT 0,
    PRIMARY KEY (id),
    KEY idx_stats_charging_items_snapshot (snapshot_id, sort_order)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS notifications (
    id          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    vehicle_id  BIGINT UNSIGNED NOT NULL,
    title       VARCHAR(128)    NOT NULL,
    body        VARCHAR(255)    NOT NULL DEFAULT '',
    kind        VARCHAR(24)     NOT NULL DEFAULT '',
    occurred_at DATETIME        NOT NULL,
    read_at     DATETIME        NULL,
    created_at  DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    KEY idx_notifications_vehicle_occurred (vehicle_id, occurred_at)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci;
