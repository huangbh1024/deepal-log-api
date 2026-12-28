-- 0002_vehicle_condition.sql — 实时车况（来自 deepal-lsp 模块上报的 VDP car_condition）
-- vehicle_conditions 存每次上报的快照（按 vehicle_id + captured_at 去重）；
-- vehicles 表上的 battery_percent / range_km / odometer_km / updated_at 是它最新的投影。

CREATE TABLE IF NOT EXISTS vehicle_conditions (
    id          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    vehicle_id  BIGINT UNSIGNED NOT NULL,
    soc         DOUBLE          NOT NULL DEFAULT 0,
    range_km    DOUBLE          NOT NULL DEFAULT 0,
    odometer_km DOUBLE          NOT NULL DEFAULT 0,
    car_status  INT             NOT NULL DEFAULT 0,
    lat         DOUBLE          NULL,
    lng         DOUBLE          NULL,
    captured_at DATETIME        NOT NULL,
    raw_json    MEDIUMTEXT      NULL,
    created_at  DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    UNIQUE KEY uk_vehicle_conditions_vehicle_captured (vehicle_id, captured_at),
    KEY idx_vehicle_conditions_vehicle_captured (vehicle_id, captured_at)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci;
