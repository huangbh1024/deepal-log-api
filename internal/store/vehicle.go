package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// vehicleRow 是 vehicles 表的一行。
type vehicleRow struct {
	ID                   int64
	Name                 string
	ModelName            string
	Powertrain           string
	EnergyType           string
	Plate                string
	Online               bool
	RangeKm              int
	BatteryPercent       int
	ModeLabel            string
	Location             string
	MaintenanceDaysLeft  int
	MaintenanceKmLeft    int
	BatteryKwh           float64
	OfficialKwhPer100Km  float64
	ReferenceKwhPer100Km float64
	TirePressureBar      float64
	NextMaintenanceKm    int
	OdometerKm           int
	MonthlyBudgetCents   int
	UpdatedAt            time.Time
}

const vehicleColumns = `id, name, model_name, powertrain, energy_type, plate, online, range_km,
	battery_percent, mode_label, location, maintenance_days_left, maintenance_km_left, battery_kwh,
	official_kwh_per_100km, reference_kwh_per_100km, tire_pressure_bar, next_maintenance_km,
	odometer_km, monthly_budget_cents, updated_at`

func scanVehicle(scan func(dest ...any) error) (*vehicleRow, error) {
	var v vehicleRow
	err := scan(
		&v.ID, &v.Name, &v.ModelName, &v.Powertrain, &v.EnergyType, &v.Plate, &v.Online, &v.RangeKm,
		&v.BatteryPercent, &v.ModeLabel, &v.Location, &v.MaintenanceDaysLeft, &v.MaintenanceKmLeft,
		&v.BatteryKwh, &v.OfficialKwhPer100Km, &v.ReferenceKwhPer100Km, &v.TirePressureBar,
		&v.NextMaintenanceKm, &v.OdometerKm, &v.MonthlyBudgetCents, &v.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &v, nil
}

// activeVehicle 取当前车辆。目前只支持一辆车：取 id 最小的那辆。
func (s *Store) activeVehicle(ctx context.Context) (*vehicleRow, error) {
	row := s.db.QueryRowContext(ctx, `SELECT `+vehicleColumns+` FROM vehicles ORDER BY id LIMIT 1`)
	vehicle, err := scanVehicle(row.Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("查询车辆: %w", err)
	}
	return vehicle, nil
}

// UpdateVehicleLocation 更新当前车辆的展示位置（如「厦门市湖里区」）。
func (s *Store) UpdateVehicleLocation(ctx context.Context, location string) error {
	vehicle, err := s.activeVehicle(ctx)
	if err != nil {
		return err
	}
	if vehicle.Location == location {
		return nil
	}
	if _, err := s.db.ExecContext(ctx,
		`UPDATE vehicles SET location = ? WHERE id = ?`, location, vehicle.ID); err != nil {
		return fmt.Errorf("更新车辆位置: %w", err)
	}
	return nil
}

func (s *Store) unreadNotificationCount(ctx context.Context, vehicleID int64) (int, error) {
	var count int
	err := s.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM notifications WHERE vehicle_id = ? AND read_at IS NULL`, vehicleID).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("统计未读提醒: %w", err)
	}
	return count, nil
}

// vehicleStatusLabel 与客户端 VehicleStatus.statusLabel 的拼法一致：`纯电 · 在线`。
func vehicleStatusLabel(vehicle *vehicleRow) string {
	state := "离线"
	if vehicle.Online {
		state = "在线"
	}
	return vehicle.Powertrain + " · " + state
}
