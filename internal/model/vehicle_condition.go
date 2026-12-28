package model

import "time"

// VehicleCondition 是一次实时车况快照，字段取自 VDP 的 car_condition 服务。
type VehicleCondition struct {
	Soc        float64   `json:"soc"`
	RangeKm    float64   `json:"rangeKm"`
	OdometerKm float64   `json:"odometerKm"`
	CarStatus  int       `json:"carStatus"`
	Lat        *float64  `json:"lat,omitempty"`
	Lng        *float64  `json:"lng,omitempty"`
	CapturedAt time.Time `json:"capturedAt"`
	ReceivedAt time.Time `json:"receivedAt"`
}

// IngestConditionInput 是 POST /api/vehicle/condition 的入参（deepal-lsp 模块上报）。
type IngestConditionInput struct {
	Soc        float64
	RangeKm    float64
	OdometerKm float64
	CarStatus  int
	Lat        *float64
	Lng        *float64
	CapturedAt time.Time
	RawJSON    string
}

// Validate 返回空串表示通过，否则返回可直接展示的中文提示。
func (in *IngestConditionInput) Validate() string {
	if in.Soc < 0 || in.Soc > 100 {
		return "soc 必须在 0~100 之间"
	}
	if in.RangeKm < 0 {
		return "rangeKm 不能为负数"
	}
	if in.OdometerKm < 0 {
		return "odometerKm 不能为负数"
	}
	return ""
}
