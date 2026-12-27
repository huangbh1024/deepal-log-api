package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/huangbh1024/deepal-log-api/internal/model"
)

// 以下两段是产品静态文案，按契约原样输出。
var managementItems = []model.ManagementItem{
	{Kind: model.ManagementCalibration, Title: "电池容量与 WLTP 标定", Subtitle: ""},
	{Kind: model.ManagementOcrClassify, Title: "OCR 票据自动归类", Subtitle: "充电截图、停车电子发票自动识别"},
	{Kind: model.ManagementBackup, Title: "能耗与账单明细备份", Subtitle: "支持云端同步与年度报表归档"},
}

var appIdentity = model.AppIdentity{
	Name:     "智行能耗 · 纯电专版",
	Version:  "v2.4.0",
	SyncNote: "数据已加密同步",
	Badge:    "最新版",
}

type ownerRow struct {
	name            string
	streakDays      int
	savedCents      int
	carbonReducedKg int
}

// ProfileOverview 实现 GET /api/profile/overview：「我的」页整屏数据。
func (s *Store) ProfileOverview(ctx context.Context) (*model.ProfileOverview, error) {
	vehicle, err := s.activeVehicle(ctx)
	if err != nil {
		return nil, err
	}
	unread, err := s.unreadNotificationCount(ctx, vehicle.ID)
	if err != nil {
		return nil, err
	}
	owner, err := s.ownerProfile(ctx, vehicle.ID)
	if err != nil {
		return nil, err
	}
	rates, err := s.electricityRates(ctx, vehicle.ID)
	if err != nil {
		return nil, err
	}
	preferences, err := s.preferences(ctx, vehicle.ID)
	if err != nil {
		return nil, err
	}

	monthStart, monthEnd := monthBounds(time.Now())
	spentCents, err := s.sumAmount(ctx, vehicle.ID, monthStart, monthEnd)
	if err != nil {
		return nil, err
	}

	return &model.ProfileOverview{
		VehicleStatusLabel:  vehicleStatusLabel(vehicle),
		UnreadNotifications: unread,
		Owner: model.OwnerProfile{
			Name:            owner.name,
			StreakDays:      owner.streakDays,
			VehicleName:     vehicle.ModelName,
			EnergyType:      vehicle.EnergyType,
			Plate:           vehicle.Plate,
			TotalKm:         vehicle.OdometerKm,
			SavedCents:      owner.savedCents,
			CarbonReducedKg: owner.carbonReducedKg,
		},
		Calibration: model.VehicleCalibration{
			BatteryKwh:          vehicle.BatteryKwh,
			OfficialKwhPer100Km: vehicle.OfficialKwhPer100Km,
		},
		Budget: model.MonthlyBudget{
			SpentCents:  spentCents,
			BudgetCents: vehicle.MonthlyBudgetCents,
		},
		Rates:           rates,
		Preferences:     preferences,
		ManagementItems: managementItems,
		AppIdentity:     appIdentity,
	}, nil
}

func (s *Store) ownerProfile(ctx context.Context, vehicleID int64) (*ownerRow, error) {
	owner := &ownerRow{}
	err := s.db.QueryRowContext(ctx, `
SELECT name, streak_days, saved_cents, carbon_reduced_kg
FROM owner_profiles WHERE vehicle_id = ?`, vehicleID).
		Scan(&owner.name, &owner.streakDays, &owner.savedCents, &owner.carbonReducedKg)
	if errors.Is(err, sql.ErrNoRows) {
		return owner, nil
	}
	if err != nil {
		return nil, fmt.Errorf("查询车主档案: %w", err)
	}
	return owner, nil
}

func (s *Store) electricityRates(ctx context.Context, vehicleID int64) ([]model.ElectricityRate, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT kind, label, price_cents_per_kwh, window_label
FROM electricity_rates WHERE vehicle_id = ? ORDER BY sort_order, id`, vehicleID)
	if err != nil {
		return nil, fmt.Errorf("查询电价档位: %w", err)
	}
	defer rows.Close()

	rates := make([]model.ElectricityRate, 0, 2)
	for rows.Next() {
		var (
			kind, label, window string
			price               int
		)
		if err := rows.Scan(&kind, &label, &price, &window); err != nil {
			return nil, fmt.Errorf("读取电价档位: %w", err)
		}
		rates = append(rates, model.ElectricityRate{
			Kind:             model.ElectricityRateKind(kind),
			Label:            label,
			PriceCentsPerKwh: price,
			WindowLabel:      window,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("遍历电价档位: %w", err)
	}
	return rates, nil
}

func (s *Store) preferences(ctx context.Context, vehicleID int64) (model.ProfilePreferences, error) {
	var prefs model.ProfilePreferences
	err := s.db.QueryRowContext(ctx, `
SELECT auto_valley_recognition, high_price_alert, ocr_auto_classify
FROM preferences WHERE vehicle_id = ?`, vehicleID).
		Scan(&prefs.AutoValleyRecognition, &prefs.HighPriceAlert, &prefs.OcrAutoClassify)
	if errors.Is(err, sql.ErrNoRows) {
		return prefs, nil
	}
	if err != nil {
		return prefs, fmt.Errorf("查询偏好开关: %w", err)
	}
	return prefs, nil
}
