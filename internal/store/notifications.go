package store

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"time"

	"github.com/huangbh1024/deepal-log-api/internal/model"
)

// Notifications 实现 GET /api/notifications（契约第 8 节「待确认」项的提案实现）：
// 返回未读提醒数与全部提醒列表（按发生时间倒序）。
func (s *Store) Notifications(ctx context.Context) (*model.NotificationsOverview, error) {
	vehicle, err := s.activeVehicle(ctx)
	if err != nil {
		return nil, err
	}
	unread, err := s.unreadNotificationCount(ctx, vehicle.ID)
	if err != nil {
		return nil, err
	}

	rows, err := s.db.QueryContext(ctx, `
SELECT id, title, body, kind, occurred_at, read_at
FROM notifications
WHERE vehicle_id = ?
ORDER BY occurred_at DESC, id DESC`, vehicle.ID)
	if err != nil {
		return nil, fmt.Errorf("查询提醒列表: %w", err)
	}
	defer rows.Close()

	items := make([]model.Notification, 0, 16)
	for rows.Next() {
		var (
			id         int64
			item       model.Notification
			occurredAt time.Time
			readAt     sql.NullTime
		)
		if err := rows.Scan(&id, &item.Title, &item.Body, &item.Kind, &occurredAt, &readAt); err != nil {
			return nil, fmt.Errorf("读取提醒列表: %w", err)
		}
		item.ID = strconv.FormatInt(id, 10)
		item.OccurredAt = occurredAt.UTC().Truncate(time.Second)
		item.Read = readAt.Valid
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("遍历提醒列表: %w", err)
	}
	return &model.NotificationsOverview{UnreadCount: unread, Items: items}, nil
}
