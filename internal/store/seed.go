package store

import (
	"context"
	"database/sql"
	"fmt"
	"math"
	"time"
)

// SeedDemo 在空库（vehicles 表没有数据）时写入一套演示数据。
//
// 数值与 deepal-log 的 mock 仓库保持一致；日期相对首次启动当天生成，
// 因此「今天 / 昨天」分组与 7 天 / 30 天 / 半年 / 一年趋势在任意一天首次启动时都成立。
// 库里已有数据时什么都不做。
func SeedDemo(ctx context.Context, db *sql.DB) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("开启种子事务: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var existing int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM vehicles`).Scan(&existing); err != nil {
		return fmt.Errorf("检查是否已有数据: %w", err)
	}
	if existing > 0 {
		return nil
	}

	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	vehicleID, err := seedVehicle(ctx, tx, now)
	if err != nil {
		return err
	}
	steps := []struct {
		table string
		run   func() error
	}{
		{"owner_profiles", func() error { return seedOwner(ctx, tx, vehicleID) }},
		{"electricity_rates", func() error { return seedRates(ctx, tx, vehicleID) }},
		{"preferences", func() error { return seedPreferences(ctx, tx, vehicleID) }},
		{"notifications", func() error { return seedNotifications(ctx, tx, vehicleID, now) }},
		{"driving_daily", func() error { return seedDriving(ctx, tx, vehicleID, today) }},
		{"stats", func() error { return seedStats(ctx, tx, vehicleID) }},
		{"records", func() error { return seedRecords(ctx, tx, vehicleID, today) }},
	}
	for _, step := range steps {
		if err := step.run(); err != nil {
			return fmt.Errorf("写入 %s 演示数据: %w", step.table, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("提交种子数据: %w", err)
	}
	return nil
}

func seedVehicle(ctx context.Context, tx *sql.Tx, now time.Time) (int64, error) {
	result, err := tx.ExecContext(ctx, `
INSERT INTO vehicles
  (name, model_name, powertrain, energy_type, plate, online, range_km, battery_percent,
   mode_label, location, maintenance_days_left, maintenance_km_left, battery_kwh,
   official_kwh_per_100km, reference_kwh_per_100km, tire_pressure_bar, next_maintenance_km,
   odometer_km, monthly_budget_cents, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		"苍蝇一号", "智界 S7 Pro", "纯电", "纯电", "粤B·D89216", true, 486, 82,
		"纯电模式", "佛山狮山", 103, 10910, 82.0, 14.5, 14.5, 2.4, 1574,
		25190, 120000, now.UTC().Truncate(time.Second),
	)
	if err != nil {
		return 0, fmt.Errorf("插入车辆: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("读取车辆 id: %w", err)
	}
	return id, nil
}

func seedOwner(ctx context.Context, tx *sql.Tx, vehicleID int64) error {
	_, err := tx.ExecContext(ctx, `
INSERT INTO owner_profiles (vehicle_id, name, streak_days, saved_cents, carbon_reduced_kg)
VALUES (?, ?, ?, ?, ?)`, vehicleID, "陈先生", 128, 482000, 3140)
	return err
}

func seedRates(ctx context.Context, tx *sql.Tx, vehicleID int64) error {
	rates := []struct {
		kind, label, window string
		price, order        int
	}{
		{"valley", "家充谷电", "23:00 – 07:00", 32, 1},
		{"flat", "平峰电价", "07:00 – 23:00", 68, 2},
	}
	for _, rate := range rates {
		if _, err := tx.ExecContext(ctx, `
INSERT INTO electricity_rates (vehicle_id, kind, label, price_cents_per_kwh, window_label, sort_order)
VALUES (?, ?, ?, ?, ?, ?)`, vehicleID, rate.kind, rate.label, rate.price, rate.window, rate.order); err != nil {
			return err
		}
	}
	return nil
}

func seedPreferences(ctx context.Context, tx *sql.Tx, vehicleID int64) error {
	_, err := tx.ExecContext(ctx, `
INSERT INTO preferences (vehicle_id, auto_valley_recognition, high_price_alert, ocr_auto_classify)
VALUES (?, 1, 1, 1)`, vehicleID)
	return err
}

func seedNotifications(ctx context.Context, tx *sql.Tx, vehicleID int64, now time.Time) error {
	items := []struct{ title, body, kind string }{
		{"超充优惠提醒", "南山科技园超充站今日 12:00–14:00 服务费 5 折", "promo"},
		{"充电完成", "家充谷电已充至 82%，本次 38.0 kWh", "charging"},
		{"保养倒计时", "距下次保养还有 103 天 / 10910 km", "maintenance"},
		{"电价提醒", "平峰时段（07:00–23:00）电价 ¥0.68/度", "price"},
		{"月度账单已生成", "上月总支出 ¥976.00，点击查看明细", "billing"},
		{"停车优惠券到账", "万象城 B2 停车满 2 小时减 5 元", "promo"},
		{"胎压检查提醒", "四轮胎压 2.4 bar，建议每月检查一次", "vehicle"},
		{"哨兵模式已触发", "车辆在驻车期间检测到异常振动", "security"},
		{"年度报告已就绪", "能耗与账单年度报告已生成，点击查看", "billing"},
		{"OTA 升级完成", "车机版本已升级至 v2.4.0", "vehicle"},
		{"充电站上新", "佛山狮山新增 6 个超充车位", "promo"},
		{"碳减排里程碑", "累计减碳 3140 kg，相当于植树 143 棵", "eco"},
	}
	for i, item := range items {
		occurredAt := now.Add(-time.Duration(i+1) * 4 * time.Hour).UTC().Truncate(time.Second)
		if _, err := tx.ExecContext(ctx, `
INSERT INTO notifications (vehicle_id, title, body, kind, occurred_at)
VALUES (?, ?, ?, ?, ?)`, vehicleID, item.title, item.body, item.kind, occurredAt); err != nil {
			return err
		}
	}
	return nil
}

// seedDriving 生成本月每日行驶数据：本月累计 2140 km（含今天 34.6 km），百公里电耗 13.8。
func seedDriving(ctx context.Context, tx *sql.Tx, vehicleID int64, today time.Time) error {
	const (
		monthKm     = 2140.0
		todayKm     = 34.6
		kwhPer100Km = 13.8
	)
	distances := make(map[int]float64)
	priorDays := today.Day() - 1
	switch priorDays {
	case 0:
		distances[today.Day()] = todayKm
	case 1:
		distances[1] = monthKm - todayKm
		distances[today.Day()] = todayKm
	default:
		remaining := monthKm - todayKm
		base := math.Round(remaining/float64(priorDays)*10) / 10
		for day := 1; day < today.Day()-1; day++ {
			distances[day] = base
		}
		distances[today.Day()-1] = math.Round((remaining-base*float64(priorDays-1))*10) / 10
		distances[today.Day()] = todayKm
	}
	for day := 1; day <= today.Day(); day++ {
		date := time.Date(today.Year(), today.Month(), day, 0, 0, 0, 0, today.Location())
		if _, err := tx.ExecContext(ctx, `
INSERT INTO driving_daily (vehicle_id, day, distance_km, kwh_per_100km)
VALUES (?, ?, ?, ?)`, vehicleID, dateString(date), distances[day], kwhPer100Km); err != nil {
			return err
		}
	}
	return nil
}

type seedDailyPoint struct {
	label string
	kwh   float64
}

type seedSplit struct {
	kind    string
	label   string
	value   float64
	unit    string
	percent int
}

type seedChargingItem struct {
	kind  string
	label string
	kwh   float64
	price int
}

type seedSnapshot struct {
	period                       string
	kwhPer100Km, wltpAchievement float64
	betterThanPercent            int
	totalKwh                     float64
	totalKm                      int
	regenKwh                     float64
	savedCents                   int
	daily                        []seedDailyPoint
	splits                       []seedSplit
	charging                     []seedChargingItem
}

var seedRecentWeekDaily = []seedDailyPoint{
	{"一", 13.2}, {"二", 12.8}, {"三", 15.4}, {"四", 12.1}, {"五", 13.9}, {"六", 15.1}, {"日", 14.0},
}

var seedSnapshots = []seedSnapshot{
	{
		period: "week", kwhPer100Km: 13.5, wltpAchievement: 92.8, betterThanPercent: 88,
		totalKwh: 68.4, totalKm: 506, regenKwh: 10.2, savedCents: 2742,
		daily: seedRecentWeekDaily,
		splits: []seedSplit{
			{"commute", "城市通勤驱动", 12.4, "per100Km", 58},
			{"highway", "高速巡航驱动", 16.2, "per100Km", 29},
			{"climate", "空调与座舱温控", 6.2, "kwh", 9},
			{"sentry", "哨兵与驻车待机", 2.7, "kwh", 4},
		},
		charging: []seedChargingItem{
			{"homeValley", "家充谷电", 34.3, 32},
			{"publicFast", "公共超充", 24.3, 126},
			{"destinationSlow", "目的地慢充", 9.8, 85},
		},
	},
	{
		period: "month", kwhPer100Km: 13.8, wltpAchievement: 91.4, betterThanPercent: 82,
		totalKwh: 295.3, totalKm: 2140, regenKwh: 42.6, savedCents: 11840,
		daily: seedRecentWeekDaily,
		splits: []seedSplit{
			{"commute", "城市通勤驱动", 12.4, "per100Km", 58},
			{"highway", "高速巡航驱动", 16.2, "per100Km", 29},
			{"climate", "空调与座舱温控", 26.6, "kwh", 9},
			{"sentry", "哨兵与驻车待机", 11.8, "kwh", 4},
		},
		charging: []seedChargingItem{
			{"homeValley", "家充谷电", 148, 32},
			{"publicFast", "公共超充", 105, 126},
			{"destinationSlow", "目的地慢充", 42, 85},
		},
	},
	{
		period: "halfYear", kwhPer100Km: 14.2, wltpAchievement: 88.9, betterThanPercent: 76,
		totalKwh: 1794, totalKm: 12630, regenKwh: 248.5, savedCents: 71930,
		daily: []seedDailyPoint{
			{"一", 14.6}, {"二", 14.1}, {"三", 15.3}, {"四", 13.7}, {"五", 14.9}, {"六", 15.6}, {"日", 14.2},
		},
		splits: []seedSplit{
			{"commute", "城市通勤驱动", 14.0, "per100Km", 55},
			{"highway", "高速巡航驱动", 16.8, "per100Km", 30},
			{"climate", "空调与座舱温控", 197.3, "kwh", 11},
			{"sentry", "哨兵与驻车待机", 71.8, "kwh", 4},
		},
		charging: []seedChargingItem{
			{"homeValley", "家充谷电", 899.2, 32},
			{"publicFast", "公共超充", 638, 126},
			{"destinationSlow", "目的地慢充", 256.8, 85},
		},
	},
	{
		period: "year", kwhPer100Km: 14.4, wltpAchievement: 87.6, betterThanPercent: 71,
		totalKwh: 3628, totalKm: 25190, regenKwh: 512.0, savedCents: 145480,
		daily: []seedDailyPoint{
			{"一", 14.8}, {"二", 15.2}, {"三", 14.3}, {"四", 14.0}, {"五", 15.5}, {"六", 14.9}, {"日", 15.1},
		},
		splits: []seedSplit{
			{"commute", "城市通勤驱动", 14.4, "per100Km", 54},
			{"highway", "高速巡航驱动", 17.1, "per100Km", 30},
			{"climate", "空调与座舱温控", 435.4, "kwh", 12},
			{"sentry", "哨兵与驻车待机", 145.1, "kwh", 4},
		},
		charging: []seedChargingItem{
			{"homeValley", "家充谷电", 1818.4, 32},
			{"publicFast", "公共超充", 1290.2, 126},
			{"destinationSlow", "目的地慢充", 519.4, 85},
		},
	},
}

func seedStats(ctx context.Context, tx *sql.Tx, vehicleID int64) error {
	for order, snapshot := range seedSnapshots {
		result, err := tx.ExecContext(ctx, `
INSERT INTO stats_snapshots
  (vehicle_id, period, kwh_per_100km, wltp_achievement_percent, better_than_percent,
   total_kwh, total_km, regen_kwh, saved_cents, sort_order)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			vehicleID, snapshot.period, snapshot.kwhPer100Km, snapshot.wltpAchievement,
			snapshot.betterThanPercent, snapshot.totalKwh, snapshot.totalKm, snapshot.regenKwh,
			snapshot.savedCents, order+1)
		if err != nil {
			return err
		}
		snapshotID, err := result.LastInsertId()
		if err != nil {
			return err
		}
		for i, point := range snapshot.daily {
			if _, err := tx.ExecContext(ctx, `
INSERT INTO stats_daily_points (snapshot_id, label, kwh_per_100km, sort_order)
VALUES (?, ?, ?, ?)`, snapshotID, point.label, point.kwh, i+1); err != nil {
				return err
			}
		}
		for i, split := range snapshot.splits {
			if _, err := tx.ExecContext(ctx, `
INSERT INTO stats_splits (snapshot_id, kind, label, value, unit, percent, sort_order)
VALUES (?, ?, ?, ?, ?, ?, ?)`, snapshotID, split.kind, split.label, split.value, split.unit, split.percent, i+1); err != nil {
				return err
			}
		}
		for i, item := range snapshot.charging {
			if _, err := tx.ExecContext(ctx, `
INSERT INTO stats_charging_items (snapshot_id, kind, label, kwh, price_cents_per_kwh, sort_order)
VALUES (?, ?, ?, ?, ?, ?)`, snapshotID, item.kind, item.label, item.kwh, item.price, i+1); err != nil {
				return err
			}
		}
	}
	return nil
}

type seedRecord struct {
	occurredAt      time.Time
	typ             string
	billCategory    string
	expenseCategory string
	kind            string
	title           string
	station         string
	amountCents     int
	kwh             float64
	unitPriceCents  int // 0 表示没有单价
	detail          string
	meta            string
	note            string
	badge           string
}

// historicalMonthlyTotals[monthsAgo] 是过去每个月的账单总额（分）。
// 这些数字让 7 天 / 30 天 / 半年 / 一年的趋势与环比都能和 mock 示例对上：
// 上月 97600（环比 -8.2%）、近 6 个月 524000、近 1 年 1048000、去年同期 959000。
var historicalMonthlyTotals = map[int]int{
	1: 97600, 2: 81800, 3: 85000, 4: 90000, 5: 80000,
	6: 100000, 7: 96000, 8: 88000, 9: 90000, 10: 70000, 11: 80000,
	12: 94750, 13: 94750, 14: 94750, 15: 94750, 16: 94750, 17: 94750, 18: 94750,
	19: 94750, 20: 94750, 21: 94750, 22: 94750, 23: 94750,
}

func seedRecords(ctx context.Context, tx *sql.Tx, vehicleID int64, today time.Time) error {
	records := currentMonthRecords(today)
	monthStart := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, today.Location())
	for monthsAgo, total := range historicalMonthlyTotals {
		records = append(records, historicalMonthRecords(monthStart.AddDate(0, -monthsAgo, 0), monthsAgo, total)...)
	}
	for _, record := range records {
		if err := insertSeedRecord(ctx, tx, vehicleID, record); err != nil {
			return fmt.Errorf("插入账单流水 %q: %w", record.title, err)
		}
	}
	return nil
}

func insertSeedRecord(ctx context.Context, tx *sql.Tx, vehicleID int64, record seedRecord) error {
	var unitPrice any
	if record.unitPriceCents > 0 {
		unitPrice = record.unitPriceCents
	}
	_, err := tx.ExecContext(ctx, `
INSERT INTO records
  (vehicle_id, type, bill_category, expense_category, kind, title, station, occurred_at,
   amount_cents, kwh, unit_price_cents_per_kwh, detail, meta, note, badge, source)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'seed')`,
		vehicleID, record.typ, record.billCategory, record.expenseCategory, record.kind,
		record.title, record.station, record.occurredAt.UTC(),
		record.amountCents, record.kwh, unitPrice,
		nullIfEmpty(record.detail), nullIfEmpty(record.meta), nullIfEmpty(record.note), nullIfEmpty(record.badge),
	)
	return err
}

func nullIfEmpty(value string) any {
	if value == "" {
		return nil
	}
	return value
}

// currentMonthRecords 是当月的 14 笔流水，合计 89600 分：
// 充电 25600 / 保养 28000 / 停车 14800 / 过路费 11200 / 洗车 7000 / 其他 3000。
func currentMonthRecords(today time.Time) []seedRecord {
	at := func(daysAgo, hour, minute int) time.Time {
		return today.AddDate(0, 0, -daysAgo).Add(time.Duration(hour)*time.Hour + time.Duration(minute)*time.Minute)
	}
	rec := func(daysAgo, hour, minute int, rest string) string {
		return seedMeta(at(daysAgo, hour, minute), today, rest)
	}
	return []seedRecord{
		{
			occurredAt: at(0, 17, 30), typ: "charge", billCategory: "charge", expenseCategory: "charging", kind: "supercharge",
			title: "超充 · 南山科技园超充站", station: "南山科技园超充站", amountCents: 6840, kwh: 54.2, unitPriceCents: 126,
			detail: "54.2 kWh", meta: rec(0, 17, 30, "54.2 kWh · 极氪超充"), note: "¥1.26/度", badge: "OCR",
		},
		{
			occurredAt: at(0, 2, 15), typ: "charge", billCategory: "charge", expenseCategory: "charging", kind: "charging",
			title: "家充谷电 · 地下车库慢充", station: "地下车库慢充", amountCents: 1216, kwh: 38.0, unitPriceCents: 32,
			detail: "38.0 kWh", meta: rec(0, 2, 15, "38.0 kWh · 谷电预约"), note: "¥0.32/度",
		},
		{
			occurredAt: at(1, 8, 42), typ: "charge", billCategory: "charge", expenseCategory: "charging", kind: "charging",
			title: "充电 · 特来电科技园站", station: "特来电科技园站", amountCents: 5110, kwh: 42.6, unitPriceCents: 120,
			detail: "42.6 kWh", meta: rec(1, 8, 42, "42.6 kWh · 快充桩"), note: "¥1.20/度",
		},
		{
			occurredAt: at(1, 21, 15), typ: "parking", billCategory: "parking", expenseCategory: "parking", kind: "parking",
			title: "停车费 · 万象城 B2", station: "万象城 B2", amountCents: 2400, detail: "3 小时",
			meta: rec(1, 21, 15, "3 小时 · 微信免密"), note: "临停",
		},
		{
			occurredAt: at(2, 14, 20), typ: "charge", billCategory: "charge", expenseCategory: "charging", kind: "charging",
			title: "充电 · 南山文体中心超充站", station: "南山文体中心超充站", amountCents: 3234, kwh: 27.0, unitPriceCents: 120,
			detail: "27.0 kWh", meta: rec(2, 14, 20, "27.0 kWh · 快充桩"), note: "¥1.20/度",
		},
		{
			occurredAt: at(3, 9, 10), typ: "toll", billCategory: "other", expenseCategory: "other", kind: "toll",
			title: "其他 · ETC 通行服务费", station: "粤通卡", amountCents: 3000,
			meta: rec(3, 9, 10, "ETC 通行服务费"), note: "ETC",
		},
		{
			occurredAt: at(8, 19, 5), typ: "charge", billCategory: "charge", expenseCategory: "charging", kind: "charging",
			title: "充电 · 龙华壹方天地超充站", station: "龙华壹方天地超充站", amountCents: 4400, kwh: 36.6, unitPriceCents: 120,
			detail: "36.6 kWh", meta: rec(8, 19, 5, "36.6 kWh · 快充桩"), note: "¥1.20/度",
		},
		{
			occurredAt: at(10, 12, 40), typ: "toll", billCategory: "other", expenseCategory: "toll", kind: "toll",
			title: "过路费 · 广深高速", station: "广深高速", amountCents: 7400,
			meta: rec(10, 12, 40, "深圳 → 东莞 · ETC"), note: "ETC",
		},
		{
			occurredAt: at(11, 20, 15), typ: "charge", billCategory: "charge", expenseCategory: "charging", kind: "charging",
			title: "充电 · 星河 COCO Park 超充站", station: "星河 COCO Park 超充站", amountCents: 4800, kwh: 40.0, unitPriceCents: 120,
			detail: "40.0 kWh", meta: rec(11, 20, 15, "40.0 kWh · 快充桩"), note: "¥1.20/度",
		},
		{
			occurredAt: at(13, 11, 0), typ: "maintenance", billCategory: "other", expenseCategory: "carWash", kind: "carWash",
			title: "洗车 · 精洗打蜡", station: "车友会合作门店", amountCents: 7000,
			meta: rec(13, 11, 0, "车友会合作门店"), note: "洗美",
		},
		{
			occurredAt: at(15, 10, 30), typ: "maintenance", billCategory: "maintenance", expenseCategory: "maintenance", kind: "maintenance",
			title: "保养 · 极氪家常规检测", station: "极氪家", amountCents: 28000,
			meta: rec(15, 10, 30, "空调滤芯 + 制动液"), note: "维保",
		},
		{
			occurredAt: at(17, 9, 0), typ: "toll", billCategory: "other", expenseCategory: "toll", kind: "toll",
			title: "过路费 · 广深沿江高速", station: "广深沿江高速", amountCents: 3800,
			meta: rec(17, 9, 0, "宝安 → 南沙 · ETC"), note: "ETC",
		},
		{
			occurredAt: at(20, 16, 20), typ: "parking", billCategory: "parking", expenseCategory: "parking", kind: "parking",
			title: "停车费 · 宝安机场 P3", station: "宝安机场 P3", amountCents: 5200, detail: "5 小时",
			meta: rec(20, 16, 20, "5 小时 · 机场停车"), note: "临停",
		},
		{
			occurredAt: at(24, 12, 50), typ: "parking", billCategory: "parking", expenseCategory: "parking", kind: "parking",
			title: "停车费 · 欢乐港湾", station: "欢乐港湾", amountCents: 7200, detail: "6 小时",
			meta: rec(24, 12, 50, "6 小时 · 周末"), note: "临停",
		},
	}
}

// seedMeta 生成账单副标题：今天 / 昨天用「HH:MM · …」，更早用「M月D日 · …」。
func seedMeta(occurredAt, today time.Time, rest string) string {
	day := time.Date(occurredAt.Year(), occurredAt.Month(), occurredAt.Day(), 0, 0, 0, 0, occurredAt.Location())
	if day.Equal(today) || day.Equal(today.AddDate(0, 0, -1)) {
		return occurredAt.Format("15:04") + " · " + rest
	}
	return fmt.Sprintf("%d月%d日 · %s", int(occurredAt.Month()), occurredAt.Day(), rest)
}

// historicalMonthRecords 把一个历史月份的总额拆成 4~6 条汇总流水。
func historicalMonthRecords(monthStart time.Time, monthsAgo, total int) []seedRecord {
	charge := total * 35 / 100
	parking := total * 15 / 100
	toll := total * 8 / 100
	carWash := total * 5 / 100
	maintenance := 0
	if monthsAgo%3 == 0 {
		maintenance = 28000
	}
	other := total - charge - parking - toll - carWash - maintenance
	if other < 0 {
		maintenance = 0
		other = total - charge - parking - toll - carWash
	}

	label := fmt.Sprintf("%d月", int(monthStart.Month()))
	day := func(d, hour, minute int) time.Time {
		return time.Date(monthStart.Year(), monthStart.Month(), d, hour, minute, 0, 0, monthStart.Location())
	}
	records := []seedRecord{
		{
			occurredAt: day(4, 10, 0), typ: "charge", billCategory: "charge", expenseCategory: "charging", kind: "charging",
			title: "充电 · " + label + "充电补能", amountCents: charge, meta: "充电补能 · 月度汇总",
		},
		{
			occurredAt: day(7, 18, 30), typ: "parking", billCategory: "parking", expenseCategory: "parking", kind: "parking",
			title: "停车费 · " + label + "停车", amountCents: parking, meta: "停车缴费 · 月度汇总",
		},
		{
			occurredAt: day(10, 9, 15), typ: "toll", billCategory: "other", expenseCategory: "toll", kind: "toll",
			title: "过路费 · " + label + "高速通行", amountCents: toll, meta: "高速通行 · 月度汇总",
		},
		{
			occurredAt: day(13, 14, 0), typ: "maintenance", billCategory: "other", expenseCategory: "carWash", kind: "carWash",
			title: "洗车 · " + label + "洗车", amountCents: carWash, meta: "洗车美容 · 月度汇总",
		},
	}
	if maintenance > 0 {
		records = append(records, seedRecord{
			occurredAt: day(16, 11, 0), typ: "maintenance", billCategory: "maintenance", expenseCategory: "maintenance", kind: "maintenance",
			title: "保养 · " + label + "常规保养", amountCents: maintenance, meta: "常规保养 · 月度汇总",
		})
	}
	if other > 0 {
		records = append(records, seedRecord{
			occurredAt: day(19, 16, 0), typ: "toll", billCategory: "other", expenseCategory: "other", kind: "toll",
			title: "其他 · " + label + "杂费", amountCents: other, meta: "其他费用 · 月度汇总",
		})
	}
	return records
}
