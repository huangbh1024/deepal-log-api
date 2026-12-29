-- 0006_widget_readings.sql — 数据源从 deepal-lsp / VDP 轮询切换为「官方桌面小组件」读数
-- vehicle_widget_readings：手机端（App 内的 AppWidgetHost）读到的实时车况快照；
-- 与原 vehicle_conditions 的区别：没有 odometer / 位置 / 胎压 / 保养，多了「昨日」三项。
-- vehicle_credentials 是服务端直连 VDP(MQTT) 的凭据，LSP 路线取消后不再使用。

CREATE TABLE IF NOT EXISTS vehicle_widget_readings (
    id                         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    vehicle_id                 BIGINT UNSIGNED NOT NULL,
    battery_percent            DOUBLE          NOT NULL DEFAULT 0,
    range_km                   DOUBLE          NOT NULL DEFAULT 0,
    status_text                VARCHAR(64)     NOT NULL DEFAULT '',
    yesterday_km               DOUBLE          NULL,
    yesterday_kwh_per_100km    DOUBLE          NULL,
    yesterday_fuel_l_per_100km DOUBLE          NULL,
    captured_at                DATETIME        NOT NULL,
    received_at                DATETIME        NOT NULL,
    PRIMARY KEY (id),
    UNIQUE KEY uk_vehicle_widget_readings_vehicle_captured (vehicle_id, captured_at),
    KEY idx_vehicle_widget_readings_vehicle_captured (vehicle_id, captured_at)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci;

DROP TABLE IF EXISTS vehicle_credentials;
