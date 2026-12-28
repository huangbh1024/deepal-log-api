-- 0005_vehicle_condition_app_fields.sql — 车况快照补上 App 首页要展示的字段
-- tire_pressure_bar：四轮胎压平均，bar（car_condition 里是 kPa：lfTyrePressure / rfTyrePressure / lrTyrePressure / rrTyrePressure）
-- maintenance_days_left / maintenance_km_left：保养剩余天数 / 里程（leaveMaintainDay / maintainMileageRemaind；车机没给时为 0）

ALTER TABLE vehicle_conditions
    ADD COLUMN tire_pressure_bar DOUBLE NOT NULL DEFAULT 0 AFTER car_status,
    ADD COLUMN maintenance_days_left INT NOT NULL DEFAULT 0 AFTER tire_pressure_bar,
    ADD COLUMN maintenance_km_left INT NOT NULL DEFAULT 0 AFTER maintenance_days_left;
