package store

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"time"

	"github.com/huangbh1024/deepal-log-api/internal/model"
)

// RecordListQuery 是 GET /api/records 的查询条件。
type RecordListQuery struct {
	Page     int
	Size     int
	Month    *time.Time // nil 表示不按月份过滤
	Category string     // 空串表示不按账单分类过滤
}

// ListRecords 实现 GET /api/records（契约第 10 节「待确认」项的提案实现）：
// 按发生时间倒序分页返回流水，可按月份与账单分类过滤。
func (s *Store) ListRecords(ctx context.Context, query RecordListQuery) (*model.RecordsPage, error) {
	vehicle, err := s.activeVehicle(ctx)
	if err != nil {
		return nil, err
	}

	where := "vehicle_id = ?"
	args := []any{vehicle.ID}
	if query.Month != nil {
		start := time.Date(query.Month.Year(), query.Month.Month(), 1, 0, 0, 0, 0, query.Month.Location())
		end := start.AddDate(0, 1, 0)
		where += " AND occurred_at >= ? AND occurred_at < ?"
		args = append(args, start.UTC(), end.UTC())
	}
	if query.Category != "" {
		where += " AND bill_category = ?"
		args = append(args, query.Category)
	}

	var total int
	if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM records WHERE "+where, args...).Scan(&total); err != nil {
		return nil, fmt.Errorf("统计流水总数: %w", err)
	}

	offset := (query.Page - 1) * query.Size
	listArgs := append(append([]any{}, args...), query.Size, offset)
	rows, err := s.db.QueryContext(ctx, `
SELECT id, type, bill_category, kind, title, station, meta, amount_cents, kwh, occurred_at, badge, note
FROM records
WHERE `+where+`
ORDER BY occurred_at DESC, id DESC
LIMIT ? OFFSET ?`, listArgs...)
	if err != nil {
		return nil, fmt.Errorf("查询流水分页: %w", err)
	}
	defer rows.Close()

	items := make([]model.RecordItem, 0, query.Size)
	for rows.Next() {
		var (
			id         int64
			item       model.RecordItem
			meta       sql.NullString
			occurredAt time.Time
			badge      sql.NullString
			note       sql.NullString
		)
		if err := rows.Scan(&id, &item.Type, &item.Category, &item.Kind, &item.Title, &item.Station,
			&meta, &item.AmountCents, &item.Kwh, &occurredAt, &badge, &note); err != nil {
			return nil, fmt.Errorf("读取流水分页: %w", err)
		}
		item.ID = strconv.FormatInt(id, 10)
		item.Meta = meta.String
		item.OccurredAt = occurredAt.UTC().Truncate(time.Second)
		if badge.Valid && badge.String != "" {
			value := badge.String
			item.Badge = &value
		}
		if note.Valid && note.String != "" {
			value := note.String
			item.Note = &value
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("遍历流水分页: %w", err)
	}
	return &model.RecordsPage{Items: items, Page: query.Page, Size: query.Size, Total: total}, nil
}
