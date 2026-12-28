-- 0004_vehicle_condition_received_at.sql — vehicle_conditions.received_at：这条快照「最后一次被写入」的时间
-- created_at 只在首次插入时写（ON DUPLICATE KEY UPDATE 不刷新），不能用来判断「手机最近有没有上报」；
-- VDP Poller 的让位逻辑（最近 source=lsp 且在 2 个轮询周期内就跳过本轮）要读 received_at。

ALTER TABLE vehicle_conditions
    ADD COLUMN received_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP AFTER source;

UPDATE vehicle_conditions SET received_at = created_at;
