package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/huangbh1024/deepal-log-api/internal/format"
	"github.com/huangbh1024/deepal-log-api/internal/model"
)

const (
	labelCharge      = "充电补能"
	labelMaintenance = "维保检测"
	labelParkingToll = "停车/高速"
)

type billRecordRow struct {
	occurredAt   time.Time
	billCategory string
	kind         string
	title        string
	meta         sql.NullString
	amountCents  int
	badge        sql.NullString
	note         sql.NullString
}

// BillsOverview 实现 GET /api/bills/overview?month=YYYY-MM：
// 返回当月全量明细（筛选 chips 计数、分组小计、日均支出都由客户端自己算）。
func (s *Store) BillsOverview(ctx context.Context, month time.Time) (*model.BillsOverview, error) {
	vehicle, err := s.activeVehicle(ctx)
	if err != nil {
		return nil, err
	}
	unread, err := s.unreadNotificationCount(ctx, vehicle.ID)
	if err != nil {
		return nil, err
	}

	monthStart := time.Date(month.Year(), month.Month(), 1, 0, 0, 0, 0, month.Location())
	monthEnd := monthStart.AddDate(0, 1, 0)
	records, err := s.listBillRecords(ctx, vehicle.ID, monthStart, monthEnd)
	if err != nil {
		return nil, err
	}

	total := 0
	buckets := map[string]int{labelCharge: 0, labelMaintenance: 0, labelParkingToll: 0}
	for _, record := range records {
		total += record.amountCents
		switch record.billCategory {
		case string(model.BillCategoryCharge):
			buckets[labelCharge] += record.amountCents
		case string(model.BillCategoryMaintenance):
			buckets[labelMaintenance] += record.amountCents
		default:
			buckets[labelParkingToll] += record.amountCents
		}
	}

	summary := model.BillMonthSummary{
		Month:       monthStart.Format("2006-01-02"),
		TotalCents:  total,
		RecordCount: len(records),
		Categories: []model.BillCategoryTotal{
			{Label: labelCharge, AmountCents: buckets[labelCharge]},
			{Label: labelMaintenance, AmountCents: buckets[labelMaintenance]},
			{Label: labelParkingToll, AmountCents: buckets[labelParkingToll]},
		},
	}

	return &model.BillsOverview{
		VehicleStatusLabel:  vehicleStatusLabel(vehicle),
		UnreadNotifications: unread,
		Summary:             summary,
		Groups:              groupBillRecords(records, monthStart, time.Now()),
	}, nil
}

func (s *Store) listBillRecords(ctx context.Context, vehicleID int64, from, to time.Time) ([]billRecordRow, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT occurred_at, bill_category, kind, title, meta, amount_cents, badge, note
FROM records
WHERE vehicle_id = ? AND occurred_at >= ? AND occurred_at < ?
ORDER BY occurred_at DESC, id DESC`, vehicleID, from.UTC(), to.UTC())
	if err != nil {
		return nil, fmt.Errorf("查询月度账单: %w", err)
	}
	defer rows.Close()

	records := make([]billRecordRow, 0, 16)
	for rows.Next() {
		var record billRecordRow
		if err := rows.Scan(&record.occurredAt, &record.billCategory, &record.kind, &record.title,
			&record.meta, &record.amountCents, &record.badge, &record.note); err != nil {
			return nil, fmt.Errorf("读取月度账单: %w", err)
		}
		records = append(records, record)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("遍历月度账单: %w", err)
	}
	return records, nil
}

// groupBillRecords 把当月流水分组：
// 当月 → 「今天 · M月D日」「昨天 · M月D日」「本月更早记录」；
// 其它月份 → 按自然日分组，标题为「M月D日」。
func groupBillRecords(records []billRecordRow, monthStart, now time.Time) []model.BillGroup {
	nowLocal := now.In(time.Local)
	today := time.Date(nowLocal.Year(), nowLocal.Month(), nowLocal.Day(), 0, 0, 0, 0, time.Local)
	yesterday := today.AddDate(0, 0, -1)
	currentMonth := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, time.Local)

	groups := make([]model.BillGroup, 0, 4)
	if monthStart.Equal(currentMonth) {
		var todayRecords, yesterdayRecords, earlierRecords []model.BillRecord
		for _, record := range records {
			day := startOfDay(record.occurredAt)
			switch {
			case day.Equal(today):
				todayRecords = append(todayRecords, toBillRecord(record))
			case day.Equal(yesterday):
				yesterdayRecords = append(yesterdayRecords, toBillRecord(record))
			default:
				earlierRecords = append(earlierRecords, toBillRecord(record))
			}
		}
		if len(todayRecords) > 0 {
			groups = append(groups, model.BillGroup{Title: "今天 · " + format.MonthDay(today), Records: todayRecords})
		}
		if len(yesterdayRecords) > 0 {
			groups = append(groups, model.BillGroup{Title: "昨天 · " + format.MonthDay(yesterday), Records: yesterdayRecords})
		}
		if len(earlierRecords) > 0 {
			groups = append(groups, model.BillGroup{Title: "本月更早记录", Records: earlierRecords})
		}
		return groups
	}

	for _, record := range records {
		title := dayTitle(record.occurredAt, nowLocal)
		if n := len(groups); n > 0 && groups[n-1].Title == title {
			groups[n-1].Records = append(groups[n-1].Records, toBillRecord(record))
			continue
		}
		groups = append(groups, model.BillGroup{Title: title, Records: []model.BillRecord{toBillRecord(record)}})
	}
	return groups
}

func startOfDay(t time.Time) time.Time {
	t = t.In(time.Local)
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.Local)
}

func dayTitle(t, now time.Time) string {
	t = t.In(time.Local)
	if t.Year() != now.Year() {
		return fmt.Sprintf("%d年%s", t.Year(), format.MonthDay(t))
	}
	return format.MonthDay(t)
}

func toBillRecord(record billRecordRow) model.BillRecord {
	item := model.BillRecord{
		Category:    record.billCategory,
		Kind:        record.kind,
		Title:       record.title,
		Meta:        record.meta.String,
		AmountCents: record.amountCents,
	}
	if record.badge.Valid && record.badge.String != "" {
		badge := record.badge.String
		item.Badge = &badge
	}
	if record.note.Valid && record.note.String != "" {
		note := record.note.String
		item.Note = &note
	}
	return item
}
