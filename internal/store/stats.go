package store

import (
	"context"
	"fmt"

	"github.com/huangbh1024/deepal-log-api/internal/model"
)

// StatsOverview 实现 GET /api/stats/overview：统计页整屏数据。
// 契约要求一次返回全部 4 个周期（week / month / halfYear / year）的快照，客户端切周期不再发请求。
func (s *Store) StatsOverview(ctx context.Context) (*model.StatsOverview, error) {
	vehicle, err := s.activeVehicle(ctx)
	if err != nil {
		return nil, err
	}
	unread, err := s.unreadNotificationCount(ctx, vehicle.ID)
	if err != nil {
		return nil, err
	}

	rows, err := s.db.QueryContext(ctx, `
SELECT id, period, kwh_per_100km, wltp_achievement_percent, better_than_percent,
       total_kwh, total_km, regen_kwh, saved_cents
FROM stats_snapshots
WHERE vehicle_id = ?
ORDER BY sort_order, id`, vehicle.ID)
	if err != nil {
		return nil, fmt.Errorf("查询统计快照: %w", err)
	}
	defer rows.Close()

	type snapshotRow struct {
		id       int64
		snapshot model.StatsSnapshot
	}
	collected := make([]snapshotRow, 0, 4)
	for rows.Next() {
		var (
			id     int64
			item   model.StatsSnapshot
			period string
			saved  int
		)
		if err := rows.Scan(&id, &period, &item.Score.KwhPer100Km, &item.Score.WltpAchievementPercent,
			&item.Score.BetterThanPercent, &item.Score.TotalKwh, &item.Score.TotalKm,
			&item.Score.RegenKwh, &saved); err != nil {
			return nil, fmt.Errorf("读取统计快照: %w", err)
		}
		item.Period = model.StatsPeriod(period)
		item.Charging.SavedCents = saved
		collected = append(collected, snapshotRow{id: id, snapshot: item})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("遍历统计快照: %w", err)
	}

	snapshots := make([]model.StatsSnapshot, 0, len(collected))
	for _, row := range collected {
		snapshot := row.snapshot
		if snapshot.Daily, err = s.statsDailyPoints(ctx, row.id); err != nil {
			return nil, err
		}
		if snapshot.Splits, err = s.statsSplits(ctx, row.id); err != nil {
			return nil, err
		}
		if snapshot.Charging.Items, err = s.statsChargingItems(ctx, row.id); err != nil {
			return nil, err
		}
		snapshots = append(snapshots, snapshot)
	}

	return &model.StatsOverview{
		VehicleStatusLabel:   vehicleStatusLabel(vehicle),
		UnreadNotifications:  unread,
		ReferenceKwhPer100Km: vehicle.ReferenceKwhPer100Km,
		DefaultPeriod:        model.PeriodMonth,
		Snapshots:            snapshots,
	}, nil
}

func (s *Store) statsDailyPoints(ctx context.Context, snapshotID int64) ([]model.DailyPoint, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT label, kwh_per_100km FROM stats_daily_points WHERE snapshot_id = ? ORDER BY sort_order, id`, snapshotID)
	if err != nil {
		return nil, fmt.Errorf("查询每日电耗柱: %w", err)
	}
	defer rows.Close()

	points := make([]model.DailyPoint, 0, 7)
	for rows.Next() {
		var point model.DailyPoint
		if err := rows.Scan(&point.Label, &point.KwhPer100Km); err != nil {
			return nil, fmt.Errorf("读取每日电耗柱: %w", err)
		}
		points = append(points, point)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("遍历每日电耗柱: %w", err)
	}
	return points, nil
}

func (s *Store) statsSplits(ctx context.Context, snapshotID int64) ([]model.EnergySplitItem, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT kind, label, value, unit, percent FROM stats_splits WHERE snapshot_id = ? ORDER BY sort_order, id`, snapshotID)
	if err != nil {
		return nil, fmt.Errorf("查询能耗拆解: %w", err)
	}
	defer rows.Close()

	items := make([]model.EnergySplitItem, 0, 4)
	for rows.Next() {
		var (
			kind, label, unit string
			value             float64
			percent           int
		)
		if err := rows.Scan(&kind, &label, &value, &unit, &percent); err != nil {
			return nil, fmt.Errorf("读取能耗拆解: %w", err)
		}
		items = append(items, model.EnergySplitItem{
			Kind:    model.EnergySplitKind(kind),
			Label:   label,
			Value:   value,
			Unit:    model.EnergySplitUnit(unit),
			Percent: percent,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("遍历能耗拆解: %w", err)
	}
	return items, nil
}

func (s *Store) statsChargingItems(ctx context.Context, snapshotID int64) ([]model.ChargingMethodItem, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT kind, label, kwh, price_cents_per_kwh FROM stats_charging_items WHERE snapshot_id = ? ORDER BY sort_order, id`, snapshotID)
	if err != nil {
		return nil, fmt.Errorf("查询补能结构: %w", err)
	}
	defer rows.Close()

	items := make([]model.ChargingMethodItem, 0, 3)
	for rows.Next() {
		var (
			kind, label string
			kwh         float64
			price       int
		)
		if err := rows.Scan(&kind, &label, &kwh, &price); err != nil {
			return nil, fmt.Errorf("读取补能结构: %w", err)
		}
		items = append(items, model.ChargingMethodItem{
			Kind:             model.ChargingMethodKind(kind),
			Label:            label,
			Kwh:              kwh,
			PriceCentsPerKwh: price,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("遍历补能结构: %w", err)
	}
	return items, nil
}
