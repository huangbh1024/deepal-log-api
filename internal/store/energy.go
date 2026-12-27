package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/huangbh1024/deepal-log-api/internal/format"
	"github.com/huangbh1024/deepal-log-api/internal/model"
)

// EnergyOverview 实现 GET /api/energy/overview：首页「智行能耗」整屏数据。
func (s *Store) EnergyOverview(ctx context.Context) (*model.EnergyOverview, error) {
	now := time.Now()
	vehicle, err := s.activeVehicle(ctx)
	if err != nil {
		return nil, err
	}
	unread, err := s.unreadNotificationCount(ctx, vehicle.ID)
	if err != nil {
		return nil, err
	}

	monthStart, monthEnd := monthBounds(now)
	previousMonthStart := monthStart.AddDate(0, -1, 0)

	monthCost, err := s.sumAmount(ctx, vehicle.ID, monthStart, monthEnd)
	if err != nil {
		return nil, err
	}
	previousMonthCost, err := s.sumAmount(ctx, vehicle.ID, previousMonthStart, monthStart)
	if err != nil {
		return nil, err
	}
	expensesByCategory, err := s.expenseByCategory(ctx, vehicle.ID, monthStart, monthEnd)
	if err != nil {
		return nil, err
	}
	monthKm, weightedKwh, err := s.drivingTotals(ctx, vehicle.ID, monthStart, monthEnd)
	if err != nil {
		return nil, err
	}
	todayKm, todayConsumption, err := s.dayDriving(ctx, vehicle.ID, now)
	if err != nil {
		return nil, err
	}
	chargesThisMonth, err := s.countChargeRecords(ctx, vehicle.ID, monthStart, monthEnd)
	if err != nil {
		return nil, err
	}
	trends, err := s.trendPeriods(ctx, vehicle.ID, now)
	if err != nil {
		return nil, err
	}
	recent, err := s.recentRecords(ctx, vehicle.ID, now)
	if err != nil {
		return nil, err
	}

	averageConsumption := 0.0
	if monthKm > 0 {
		averageConsumption = round1(weightedKwh / monthKm)
	}

	items := make([]model.ExpenseItem, 0, len(model.ExpenseCategoryOrder))
	expensesTotal := 0
	for _, category := range model.ExpenseCategoryOrder {
		amount := expensesByCategory[category]
		expensesTotal += amount
		items = append(items, model.ExpenseItem{Category: category, AmountCents: amount})
	}

	return &model.EnergyOverview{
		Vehicle: model.VehicleStatus{
			Name:                vehicle.Name,
			Powertrain:          vehicle.Powertrain,
			Online:              vehicle.Online,
			RangeKm:             vehicle.RangeKm,
			BatteryPercent:      vehicle.BatteryPercent,
			UpdatedAt:           vehicle.UpdatedAt.UTC().Truncate(time.Second),
			ModeLabel:           vehicle.ModeLabel,
			Location:            vehicle.Location,
			MaintenanceDaysLeft: vehicle.MaintenanceDaysLeft,
			MaintenanceKmLeft:   vehicle.MaintenanceKmLeft,
			UnreadNotifications: unread,
		},
		Cost: model.CostSummary{
			CostPerKmCents:            ratioCents(monthCost, monthKm),
			MonthOverMonthPercent:     percentChange(monthCost, previousMonthCost),
			MonthCostCents:            monthCost,
			MonthKm:                   int(math.Round(monthKm)),
			ElectricityCostPerKmCents: ratioCents(expensesByCategory[model.ExpenseCharging], monthKm),
		},
		QuickMetrics: model.QuickMetrics{
			TodayDistanceKm:               round1(todayKm),
			TodayConsumptionKwhPer100Km:   round1(todayConsumption),
			AverageConsumptionKwhPer100Km: averageConsumption,
			ChargesThisMonth:              chargesThisMonth,
			TirePressureBar:               vehicle.TirePressureBar,
			NextMaintenanceKm:             vehicle.NextMaintenanceKm,
		},
		TrendPeriods:  trends,
		Expenses:      model.ExpenseBreakdown{TotalCents: expensesTotal, Items: items},
		RecentRecords: recent,
	}, nil
}

func (s *Store) sumAmount(ctx context.Context, vehicleID int64, from, to time.Time) (int, error) {
	var total int
	err := s.db.QueryRowContext(ctx, `
SELECT COALESCE(SUM(amount_cents), 0) FROM records
WHERE vehicle_id = ? AND occurred_at >= ? AND occurred_at < ?`, vehicleID, from.UTC(), to.UTC()).Scan(&total)
	if err != nil {
		return 0, fmt.Errorf("汇总区间金额: %w", err)
	}
	return total, nil
}

func (s *Store) expenseByCategory(ctx context.Context, vehicleID int64, from, to time.Time) (map[model.ExpenseCategory]int, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT expense_category, COALESCE(SUM(amount_cents), 0) FROM records
WHERE vehicle_id = ? AND occurred_at >= ? AND occurred_at < ?
GROUP BY expense_category`, vehicleID, from.UTC(), to.UTC())
	if err != nil {
		return nil, fmt.Errorf("按分类汇总开销: %w", err)
	}
	defer rows.Close()

	totals := make(map[model.ExpenseCategory]int, len(model.ExpenseCategoryOrder))
	for rows.Next() {
		var category string
		var amount int
		if err := rows.Scan(&category, &amount); err != nil {
			return nil, fmt.Errorf("读取分类开销: %w", err)
		}
		totals[model.ExpenseCategory(category)] += amount
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("遍历分类开销: %w", err)
	}
	return totals, nil
}

// drivingTotals 返回区间内的总里程与「里程 × 百公里电耗」之和（用于算加权平均电耗）。
func (s *Store) drivingTotals(ctx context.Context, vehicleID int64, from, to time.Time) (distanceKm, weightedKwhPer100 float64, err error) {
	err = s.db.QueryRowContext(ctx, `
SELECT COALESCE(SUM(distance_km), 0), COALESCE(SUM(distance_km * kwh_per_100km), 0)
FROM driving_daily WHERE vehicle_id = ? AND day >= ? AND day < ?`,
		vehicleID, dateString(from), dateString(to)).Scan(&distanceKm, &weightedKwhPer100)
	if err != nil {
		return 0, 0, fmt.Errorf("汇总区间行驶数据: %w", err)
	}
	return distanceKm, weightedKwhPer100, nil
}

func (s *Store) dayDriving(ctx context.Context, vehicleID int64, day time.Time) (distanceKm, kwhPer100Km float64, err error) {
	err = s.db.QueryRowContext(ctx, `
SELECT distance_km, kwh_per_100km FROM driving_daily WHERE vehicle_id = ? AND day = ?`,
		vehicleID, dateString(day)).Scan(&distanceKm, &kwhPer100Km)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, 0, nil
	}
	if err != nil {
		return 0, 0, fmt.Errorf("查询当日行驶数据: %w", err)
	}
	return distanceKm, kwhPer100Km, nil
}

func (s *Store) countChargeRecords(ctx context.Context, vehicleID int64, from, to time.Time) (int, error) {
	var count int
	err := s.db.QueryRowContext(ctx, `
SELECT COUNT(*) FROM records WHERE vehicle_id = ? AND type = 'charge' AND occurred_at >= ? AND occurred_at < ?`,
		vehicleID, from.UTC(), to.UTC()).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("统计本月充电次数: %w", err)
	}
	return count, nil
}

// trendPeriods 按滚动窗口（7 天 / 30 天 / 近半年 / 近一年）汇总开销，
// savedVsPreviousCents = 上一同长度周期总额 − 当前周期总额（负数表示比上期多花）。
func (s *Store) trendPeriods(ctx context.Context, vehicleID int64, now time.Time) ([]model.TrendPeriod, error) {
	type window struct {
		rangeValue model.TrendRange
		start      time.Time
		prevStart  time.Time
	}
	windows := []window{
		{model.TrendSevenDays, now.Add(-7 * 24 * time.Hour), now.Add(-14 * 24 * time.Hour)},
		{model.TrendThirtyDays, now.Add(-30 * 24 * time.Hour), now.Add(-60 * 24 * time.Hour)},
		{model.TrendSixMonths, now.AddDate(0, -6, 0), now.AddDate(0, -12, 0)},
		{model.TrendOneYear, now.AddDate(-1, 0, 0), now.AddDate(-2, 0, 0)},
	}

	periods := make([]model.TrendPeriod, 0, len(windows))
	for _, w := range windows {
		current, err := s.sumAmount(ctx, vehicleID, w.start, now)
		if err != nil {
			return nil, err
		}
		previous, err := s.sumAmount(ctx, vehicleID, w.prevStart, w.start)
		if err != nil {
			return nil, err
		}
		periods = append(periods, model.TrendPeriod{
			Range:                w.rangeValue,
			TotalCents:           current,
			SavedVsPreviousCents: previous - current,
		})
	}
	return periods, nil
}

// recentRecords 取最近 3 条「充电 / 停车」流水（契约的 RecentRecord.kind 只定义了这三类语义）。
func (s *Store) recentRecords(ctx context.Context, vehicleID int64, now time.Time) ([]model.RecentRecord, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT kind, title, occurred_at, amount_cents, kwh, detail, unit_price_cents_per_kwh
FROM records
WHERE vehicle_id = ? AND type IN ('charge', 'parking')
ORDER BY occurred_at DESC, id DESC
LIMIT 3`, vehicleID)
	if err != nil {
		return nil, fmt.Errorf("查询最近记录: %w", err)
	}
	defer rows.Close()

	records := make([]model.RecentRecord, 0, 3)
	for rows.Next() {
		var (
			kind       string
			title      string
			occurredAt time.Time
			amount     int
			kwh        float64
			detail     sql.NullString
			unitPrice  sql.NullInt64
		)
		if err := rows.Scan(&kind, &title, &occurredAt, &amount, &kwh, &detail, &unitPrice); err != nil {
			return nil, fmt.Errorf("读取最近记录: %w", err)
		}
		detailText := detail.String
		if detailText == "" && kwh > 0 {
			detailText = format.Kwh(kwh)
		}
		item := model.RecentRecord{
			Kind:          model.EnergyRecordKind(kind),
			Title:         title,
			OccurredLabel: format.OccurredLabel(occurredAt, now),
			Detail:        detailText,
			AmountCents:   amount,
		}
		if unitPrice.Valid {
			label := format.UnitPrice(int(unitPrice.Int64))
			item.UnitPriceLabel = &label
		}
		records = append(records, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("遍历最近记录: %w", err)
	}
	return records, nil
}
