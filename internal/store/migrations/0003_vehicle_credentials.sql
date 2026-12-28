-- 0003_vehicle_credentials.sql — 服务端直连 VDP(MQTT) 轮询车况
-- vehicle_credentials：直连要用的 4 个凭据（来自 deepal-lsp 的 creds.json，POST /api/vehicle/credentials 上传）。
-- vehicle_conditions.source：这条快照是手机模块上报（lsp）还是服务端轮询（vdp）来的。

CREATE TABLE IF NOT EXISTS vehicle_credentials (
    vehicle_id     BIGINT UNSIGNED NOT NULL,
    vcs_token      VARCHAR(191)    NOT NULL DEFAULT '',
    car_id         VARCHAR(64)     NOT NULL DEFAULT '',
    tbox_device_id VARCHAR(64)     NOT NULL DEFAULT '',
    device_id      VARCHAR(64)     NOT NULL DEFAULT '',
    updated_at     DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (vehicle_id)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci;

ALTER TABLE vehicle_conditions
    ADD COLUMN source VARCHAR(16) NOT NULL DEFAULT '' AFTER raw_json;
