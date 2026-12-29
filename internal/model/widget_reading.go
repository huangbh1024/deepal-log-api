package model

import "time"

// WidgetReading 是一次从深蓝官方桌面小组件里读出来的车况（不依赖 root / LSP）。
//
// 它取代了原来的 VehicleCondition（deepal-lsp 上报 / VDP 轮询的 car_condition）：
// 小组件能拿到的只有续航、电量、状态文案和「昨日」三项，拿不到的字段一律没有。
type WidgetReading struct {
	BatteryPercent         float64   `json:"batteryPercent"`
	RangeKm                float64   `json:"rangeKm"`
	StatusText             string    `json:"statusText"`
	YesterdayKm            *float64  `json:"yesterdayKm,omitempty"`
	YesterdayKwhPer100Km   *float64  `json:"yesterdayKwhPer100Km,omitempty"`
	YesterdayFuelLPer100Km *float64  `json:"yesterdayFuelLPer100Km,omitempty"`
	CapturedAt             time.Time `json:"capturedAt"`
	ReceivedAt             time.Time `json:"receivedAt"`
}

// WidgetReadingInput 是 POST /api/vehicle/widget-reading 的入参。
type WidgetReadingInput struct {
	BatteryPercent         float64
	RangeKm                float64
	StatusText             string
	YesterdayKm            *float64
	YesterdayKwhPer100Km   *float64
	YesterdayFuelLPer100Km *float64
	CapturedAt             time.Time
}

// Validate 返回空串表示通过，否则返回可直接展示的中文提示。
func (in *WidgetReadingInput) Validate() string {
	if in.BatteryPercent < 0 || in.BatteryPercent > 100 {
		return "batteryPercent 必须在 0~100 之间"
	}
	if in.RangeKm < 0 {
		return "rangeKm 不能为负数"
	}
	if in.YesterdayKm != nil && *in.YesterdayKm < 0 {
		return "yesterdayKm 不能为负数"
	}
	if in.YesterdayKwhPer100Km != nil && *in.YesterdayKwhPer100Km < 0 {
		return "yesterdayKwhPer100Km 不能为负数"
	}
	if in.YesterdayFuelLPer100Km != nil && *in.YesterdayFuelLPer100Km < 0 {
		return "yesterdayFuelLPer100Km 不能为负数"
	}
	return ""
}
