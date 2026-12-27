package store

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/huangbh1024/deepal-log-api/internal/format"
	"github.com/huangbh1024/deepal-log-api/internal/model"
)

// 记账类型 → （账单分类、开销构成分类、图标语义、标题前缀）。
var recordTypeMapping = map[model.RecordType]struct {
	billCategory    string
	expenseCategory string
	kind            string
	titlePrefix     string
}{
	model.RecordTypeCharge:      {"charge", "charging", "charging", "充电"},
	model.RecordTypeParking:     {"parking", "parking", "parking", "停车费"},
	model.RecordTypeMaintenance: {"maintenance", "maintenance", "maintenance", "保养"},
	model.RecordTypeToll:        {"other", "toll", "toll", "过路费"},
}

// CreateRecord 实现 POST /api/records：落库一笔「记一笔」流水。
// 成功后，四个 overview 接口（当月花费、账单明细、最近记录、预算已用）会立刻反映新记录。
func (s *Store) CreateRecord(ctx context.Context, input model.NewRecordInput) (*model.CreatedRecord, error) {
	vehicle, err := s.activeVehicle(ctx)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	occurredAt := now
	if input.OccurredAt != nil {
		occurredAt = input.OccurredAt.In(now.Location())
	}
	occurredAt = occurredAt.Truncate(time.Second).UTC()
	createdAt := now.Truncate(time.Second).UTC()

	mapping := recordTypeMapping[model.RecordType(input.Type)]
	title := mapping.titlePrefix
	if input.Station != "" {
		title += " · " + input.Station
	}
	detail := ""
	meta := format.Clock(occurredAt)
	if model.RecordType(input.Type) == model.RecordTypeCharge {
		detail = format.Kwh(input.Kwh)
		meta += " · " + detail
	}

	var unitPrice, note, odometer, detailValue any
	if input.UnitPriceCentsPerKwh != nil {
		unitPrice = *input.UnitPriceCentsPerKwh
		note = format.UnitPrice(*input.UnitPriceCentsPerKwh)
	}
	if input.OdometerKm != nil {
		odometer = *input.OdometerKm
	}
	if detail != "" {
		detailValue = detail
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("开启记账事务: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	result, err := tx.ExecContext(ctx, `
INSERT INTO records
  (vehicle_id, type, bill_category, expense_category, kind, title, station, occurred_at,
   amount_cents, kwh, unit_price_cents_per_kwh, odometer_km, detail, meta, note, badge, source)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NULL, 'manual')`,
		vehicle.ID, string(model.RecordType(input.Type)), mapping.billCategory, mapping.expenseCategory,
		mapping.kind, title, input.Station, occurredAt, input.CostCents, input.Kwh,
		unitPrice, odometer, detailValue, meta, note)
	if err != nil {
		return nil, fmt.Errorf("插入记账流水: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("读取新流水 id: %w", err)
	}
	if input.OdometerKm != nil && *input.OdometerKm > vehicle.OdometerKm {
		if _, err := tx.ExecContext(ctx,
			`UPDATE vehicles SET odometer_km = ? WHERE id = ?`, *input.OdometerKm, vehicle.ID); err != nil {
			return nil, fmt.Errorf("更新车辆总里程: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("提交记账事务: %w", err)
	}

	return &model.CreatedRecord{
		ID:         strconv.FormatInt(id, 10),
		Type:       input.Type,
		Station:    input.Station,
		Kwh:        input.Kwh,
		CostCents:  input.CostCents,
		OccurredAt: occurredAt,
		CreatedAt:  createdAt,
	}, nil
}
