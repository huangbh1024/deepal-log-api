package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/huangbh1024/deepal-log-api/internal/model"
)

// SetLocationHook 设置最新车况写入后的位置回调（必须非阻塞）；需在开始并发处理请求前调用。
func (s *Store) SetLocationHook(fn func(lat, lng float64)) {
	s.locationHook = fn
}

// SaveVehicleCondition 落一次车况快照，并把最新值投影到 vehicles 表
// —— GET /api/energy/overview 的 vehicle.batteryPercent / rangeKm 就读那里。
func (s *Store) SaveVehicleCondition(ctx context.Context, in model.IngestConditionInput) (*model.VehicleCondition, error) {
	vehicle, err := s.activeVehicle(ctx)
	if err != nil {
		return nil, err
	}
	capturedAt := in.CapturedAt.UTC().Truncate(time.Second)
	receivedAt := time.Now().UTC().Truncate(time.Second)

	var lat, lng any
	if in.Lat != nil {
		lat = *in.Lat
	}
	if in.Lng != nil {
		lng = *in.Lng
	}

	if _, err := s.db.ExecContext(ctx, `
INSERT INTO vehicle_conditions
	(vehicle_id, soc, range_km, odometer_km, car_status, tire_pressure_bar, maintenance_days_left,
	 maintenance_km_left, lat, lng, captured_at, raw_json, source, received_at, created_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?) AS new
ON DUPLICATE KEY UPDATE
	soc = new.soc, range_km = new.range_km, odometer_km = new.odometer_km, car_status = new.car_status,
	tire_pressure_bar = new.tire_pressure_bar, maintenance_days_left = new.maintenance_days_left,
	maintenance_km_left = new.maintenance_km_left,
	lat = new.lat, lng = new.lng, raw_json = new.raw_json, source = new.source, received_at = new.received_at`,
		vehicle.ID, in.Soc, in.RangeKm, in.OdometerKm, in.CarStatus, in.TirePressureBar,
		in.MaintenanceDaysLeft, in.MaintenanceKmLeft, lat, lng, capturedAt, in.RawJSON,
		in.Source, receivedAt, receivedAt); err != nil {
		return nil, fmt.Errorf("写入车况快照: %w", err)
	}

	// updated_at 只会前进：旧快照（车睡着时回的是最后一次缓存）不会把新数据盖回去。
	// 胎压 / 保养这几个 App 要展示的字段车机偶尔给 0（= 没这项数据），值为 0 时保留库里的旧值。
	result, err := s.db.ExecContext(ctx, `
UPDATE vehicles
SET battery_percent = ?, range_km = ?, odometer_km = ?, updated_at = ?,
	tire_pressure_bar = IF(? > 0, ?, tire_pressure_bar),
	maintenance_days_left = IF(? > 0, ?, maintenance_days_left),
	maintenance_km_left = IF(? > 0, ?, maintenance_km_left),
	next_maintenance_km = IF(? > 0, ?, next_maintenance_km)
WHERE id = ? AND updated_at <= ?`,
		int(math.Round(in.Soc)), int(math.Round(in.RangeKm)), int(math.Round(in.OdometerKm)),
		capturedAt,
		in.TirePressureBar, in.TirePressureBar,
		in.MaintenanceDaysLeft, in.MaintenanceDaysLeft,
		in.MaintenanceKmLeft, in.MaintenanceKmLeft,
		in.MaintenanceKmLeft, in.MaintenanceKmLeft,
		vehicle.ID, capturedAt)
	if err != nil {
		return nil, fmt.Errorf("更新车辆最新车况: %w", err)
	}
	if affected, err := result.RowsAffected(); err == nil && affected > 0 &&
		s.locationHook != nil && in.Lat != nil && in.Lng != nil {
		s.locationHook(*in.Lat, *in.Lng)
	}

	return &model.VehicleCondition{
		Soc:                 in.Soc,
		RangeKm:             in.RangeKm,
		OdometerKm:          in.OdometerKm,
		CarStatus:           in.CarStatus,
		Lat:                 in.Lat,
		Lng:                 in.Lng,
		TirePressureBar:     in.TirePressureBar,
		MaintenanceDaysLeft: in.MaintenanceDaysLeft,
		MaintenanceKmLeft:   in.MaintenanceKmLeft,
		CapturedAt:          capturedAt,
		ReceivedAt:          receivedAt,
		Source:              in.Source,
	}, nil
}

// LatestVehicleCondition 取最近一次上报的车况快照，没有则返回 ErrNotFound。
func (s *Store) LatestVehicleCondition(ctx context.Context) (*model.VehicleCondition, error) {
	vehicle, err := s.activeVehicle(ctx)
	if err != nil {
		return nil, err
	}

	var (
		condition  model.VehicleCondition
		lat, lng   sql.NullFloat64
		receivedAt time.Time
	)
	err = s.db.QueryRowContext(ctx, `
SELECT soc, range_km, odometer_km, car_status, tire_pressure_bar, maintenance_days_left,
       maintenance_km_left, lat, lng, captured_at, received_at, source
FROM vehicle_conditions
WHERE vehicle_id = ?
ORDER BY captured_at DESC, id DESC
LIMIT 1`, vehicle.ID).Scan(
		&condition.Soc, &condition.RangeKm, &condition.OdometerKm, &condition.CarStatus,
		&condition.TirePressureBar, &condition.MaintenanceDaysLeft, &condition.MaintenanceKmLeft,
		&lat, &lng, &condition.CapturedAt, &receivedAt, &condition.Source)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("查询最新车况: %w", err)
	}
	if lat.Valid {
		condition.Lat = &lat.Float64
	}
	if lng.Valid {
		condition.Lng = &lng.Float64
	}
	condition.CapturedAt = condition.CapturedAt.UTC()
	condition.ReceivedAt = receivedAt.UTC()
	return &condition, nil
}
