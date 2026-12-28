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
	(vehicle_id, soc, range_km, odometer_km, car_status, lat, lng, captured_at, raw_json, source, received_at, created_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?) AS new
ON DUPLICATE KEY UPDATE
	soc = new.soc, range_km = new.range_km, odometer_km = new.odometer_km, car_status = new.car_status,
	lat = new.lat, lng = new.lng, raw_json = new.raw_json, source = new.source, received_at = new.received_at`,
		vehicle.ID, in.Soc, in.RangeKm, in.OdometerKm, in.CarStatus, lat, lng, capturedAt, in.RawJSON,
		in.Source, receivedAt, receivedAt); err != nil {
		return nil, fmt.Errorf("写入车况快照: %w", err)
	}

	// updated_at 只会前进：旧快照（车睡着时回的是最后一次缓存）不会把新数据盖回去。
	if _, err := s.db.ExecContext(ctx, `
UPDATE vehicles
SET battery_percent = ?, range_km = ?, odometer_km = ?, updated_at = ?
WHERE id = ? AND updated_at <= ?`,
		int(math.Round(in.Soc)), int(math.Round(in.RangeKm)), int(math.Round(in.OdometerKm)),
		capturedAt, vehicle.ID, capturedAt); err != nil {
		return nil, fmt.Errorf("更新车辆最新车况: %w", err)
	}

	return &model.VehicleCondition{
		Soc:        in.Soc,
		RangeKm:    in.RangeKm,
		OdometerKm: in.OdometerKm,
		CarStatus:  in.CarStatus,
		Lat:        in.Lat,
		Lng:        in.Lng,
		CapturedAt: capturedAt,
		ReceivedAt: receivedAt,
		Source:     in.Source,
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
SELECT soc, range_km, odometer_km, car_status, lat, lng, captured_at, received_at, source
FROM vehicle_conditions
WHERE vehicle_id = ?
ORDER BY captured_at DESC, id DESC
LIMIT 1`, vehicle.ID).Scan(
		&condition.Soc, &condition.RangeKm, &condition.OdometerKm, &condition.CarStatus,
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
