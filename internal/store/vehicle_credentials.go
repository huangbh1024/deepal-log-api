package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/huangbh1024/deepal-log-api/internal/model"
)

// SaveVehicleCredentials 保存 / 覆盖 VDP 直连凭据（每个车辆一条）。
func (s *Store) SaveVehicleCredentials(ctx context.Context, creds model.VehicleCredentials) error {
	vehicle, err := s.activeVehicle(ctx)
	if err != nil {
		return err
	}
	if _, err := s.db.ExecContext(ctx, `
INSERT INTO vehicle_credentials (vehicle_id, vcs_token, car_id, tbox_device_id, device_id)
VALUES (?, ?, ?, ?, ?) AS new
ON DUPLICATE KEY UPDATE
	vcs_token = new.vcs_token, car_id = new.car_id,
	tbox_device_id = new.tbox_device_id, device_id = new.device_id`,
		vehicle.ID, creds.VcsToken, creds.CarID, creds.TboxDeviceID, creds.DeviceID); err != nil {
		return fmt.Errorf("保存 VDP 凭据: %w", err)
	}
	return nil
}

// VehicleCredentials 取已保存的 VDP 直连凭据，没有则返回 ErrNotFound。
func (s *Store) VehicleCredentials(ctx context.Context) (*model.VehicleCredentials, error) {
	vehicle, err := s.activeVehicle(ctx)
	if err != nil {
		return nil, err
	}
	var creds model.VehicleCredentials
	err = s.db.QueryRowContext(ctx, `
SELECT vcs_token, car_id, tbox_device_id, device_id FROM vehicle_credentials WHERE vehicle_id = ?`,
		vehicle.ID).Scan(&creds.VcsToken, &creds.CarID, &creds.TboxDeviceID, &creds.DeviceID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("查询 VDP 凭据: %w", err)
	}
	return &creds, nil
}
