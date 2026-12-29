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

// SaveWidgetReading 落一条「官方小组件」读数，并把 batteryPercent / rangeKm / updatedAt
// 投影到 vehicles 表 —— GET /api/energy/overview 的 vehicle 卡片读那里。
func (s *Store) SaveWidgetReading(ctx context.Context, in model.WidgetReadingInput) (*model.WidgetReading, error) {
	vehicle, err := s.activeVehicle(ctx)
	if err != nil {
		return nil, err
	}
	capturedAt := in.CapturedAt.UTC().Truncate(time.Second)
	receivedAt := time.Now().UTC().Truncate(time.Second)

	if _, err := s.db.ExecContext(ctx, `
INSERT INTO vehicle_widget_readings
	(vehicle_id, battery_percent, range_km, status_text, yesterday_km, yesterday_kwh_per_100km,
	 yesterday_fuel_l_per_100km, captured_at, received_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?) AS new
ON DUPLICATE KEY UPDATE
	battery_percent = new.battery_percent, range_km = new.range_km, status_text = new.status_text,
	yesterday_km = new.yesterday_km, yesterday_kwh_per_100km = new.yesterday_kwh_per_100km,
	yesterday_fuel_l_per_100km = new.yesterday_fuel_l_per_100km, received_at = new.received_at`,
		vehicle.ID, in.BatteryPercent, in.RangeKm, in.StatusText,
		nullableFloat(in.YesterdayKm), nullableFloat(in.YesterdayKwhPer100Km),
		nullableFloat(in.YesterdayFuelLPer100Km), capturedAt, receivedAt); err != nil {
		return nil, fmt.Errorf("写入小组件读数: %w", err)
	}

	// updated_at 只会前进：小组件里的 HH:mm 可能来自昨天，别让旧读数把新数据盖回去。
	if _, err := s.db.ExecContext(ctx, `
UPDATE vehicles
SET battery_percent = ?, range_km = ?, updated_at = ?
WHERE id = ? AND updated_at <= ?`,
		int(math.Round(in.BatteryPercent)), int(math.Round(in.RangeKm)), capturedAt,
		vehicle.ID, capturedAt); err != nil {
		return nil, fmt.Errorf("更新车辆最新车况: %w", err)
	}

	return &model.WidgetReading{
		BatteryPercent:         in.BatteryPercent,
		RangeKm:                in.RangeKm,
		StatusText:             in.StatusText,
		YesterdayKm:            in.YesterdayKm,
		YesterdayKwhPer100Km:   in.YesterdayKwhPer100Km,
		YesterdayFuelLPer100Km: in.YesterdayFuelLPer100Km,
		CapturedAt:             capturedAt,
		ReceivedAt:             receivedAt,
	}, nil
}

// LatestWidgetReading 取最近一条小组件读数，没有则返回 ErrNotFound。
func (s *Store) LatestWidgetReading(ctx context.Context) (*model.WidgetReading, error) {
	vehicle, err := s.activeVehicle(ctx)
	if err != nil {
		return nil, err
	}

	var (
		reading                                  model.WidgetReading
		yesterdayKm, yesterdayKwh, yesterdayFuel sql.NullFloat64
	)
	err = s.db.QueryRowContext(ctx, `
SELECT battery_percent, range_km, status_text, yesterday_km, yesterday_kwh_per_100km,
       yesterday_fuel_l_per_100km, captured_at, received_at
FROM vehicle_widget_readings
WHERE vehicle_id = ?
ORDER BY captured_at DESC, id DESC
LIMIT 1`, vehicle.ID).Scan(
		&reading.BatteryPercent, &reading.RangeKm, &reading.StatusText,
		&yesterdayKm, &yesterdayKwh, &yesterdayFuel,
		&reading.CapturedAt, &reading.ReceivedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("查询最新小组件读数: %w", err)
	}
	reading.YesterdayKm = nullableFloatPtr(yesterdayKm)
	reading.YesterdayKwhPer100Km = nullableFloatPtr(yesterdayKwh)
	reading.YesterdayFuelLPer100Km = nullableFloatPtr(yesterdayFuel)
	reading.CapturedAt = reading.CapturedAt.UTC()
	reading.ReceivedAt = reading.ReceivedAt.UTC()
	return &reading, nil
}

func nullableFloat(v *float64) any {
	if v == nil {
		return nil
	}
	return *v
}

func nullableFloatPtr(v sql.NullFloat64) *float64 {
	if !v.Valid {
		return nil
	}
	value := v.Float64
	return &value
}
