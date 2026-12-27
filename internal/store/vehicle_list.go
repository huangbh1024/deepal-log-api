package store

import (
	"context"
	"fmt"
	"strconv"

	"github.com/huangbh1024/deepal-log-api/internal/model"
)

// Vehicles 实现 GET /api/vehicles（契约第 9 节「待确认」项的提案实现）：
// 返回全部车辆并标记当前车辆（id 最小的那辆，与 activeVehicle 的约定一致）。
func (s *Store) Vehicles(ctx context.Context) (*model.VehiclesOverview, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT id, name, model_name, plate, powertrain, online
FROM vehicles ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("查询车辆列表: %w", err)
	}
	defer rows.Close()

	vehicles := make([]model.VehicleSummary, 0, 4)
	activeID := ""
	for rows.Next() {
		var (
			id                     int64
			name, modelName, plate string
			powertrain             string
			online                 bool
		)
		if err := rows.Scan(&id, &name, &modelName, &plate, &powertrain, &online); err != nil {
			return nil, fmt.Errorf("读取车辆列表: %w", err)
		}
		summary := model.VehicleSummary{
			ID:         strconv.FormatInt(id, 10),
			Name:       name,
			ModelName:  modelName,
			Plate:      plate,
			Powertrain: powertrain,
			Online:     online,
		}
		if activeID == "" {
			activeID = summary.ID
			summary.Active = true
		}
		vehicles = append(vehicles, summary)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("遍历车辆列表: %w", err)
	}
	return &model.VehiclesOverview{ActiveVehicleID: activeID, Vehicles: vehicles}, nil
}
