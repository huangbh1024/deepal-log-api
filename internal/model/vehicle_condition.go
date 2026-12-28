package model

import "time"

// 车况快照的来源（VehicleCondition.Source）。
const (
	// ConditionSourceModule 是手机上的 deepal-lsp 模块上报（POST /api/vehicle/condition）。
	ConditionSourceModule = "lsp"
	// ConditionSourceVDP 是服务端直连 VDP(MQTT) 轮询（internal/vdp）。
	ConditionSourceVDP = "vdp"
)

// VehicleCondition 是一次实时车况快照，字段取自 VDP 的 car_condition 服务。
type VehicleCondition struct {
	Soc        float64  `json:"soc"`
	RangeKm    float64  `json:"rangeKm"`
	OdometerKm float64  `json:"odometerKm"`
	CarStatus  int      `json:"carStatus"`
	Lat        *float64 `json:"lat,omitempty"`
	Lng        *float64 `json:"lng,omitempty"`
	// TirePressureBar 是四轮胎压平均（kPa → bar），App 首页「车况胎压」读它。
	TirePressureBar float64 `json:"tirePressureBar"`
	// MaintenanceDaysLeft / MaintenanceKmLeft 是保养剩余天数 / 里程（车机没给时为 0）。
	MaintenanceDaysLeft int       `json:"maintenanceDaysLeft"`
	MaintenanceKmLeft   int       `json:"maintenanceKmLeft"`
	CapturedAt          time.Time `json:"capturedAt"`
	ReceivedAt          time.Time `json:"receivedAt"`
	// Source 是这条快照哪来的：lsp = 手机上的 deepal-lsp 模块上报；vdp = 服务端直连 MQTT 轮询。
	Source string `json:"source,omitempty"`
}

// IngestConditionInput 是 POST /api/vehicle/condition 的入参（deepal-lsp 模块上报）。
type IngestConditionInput struct {
	Soc        float64
	RangeKm    float64
	OdometerKm float64
	CarStatus  int
	Lat        *float64
	Lng        *float64
	// 下面三个由 FillDerived() 从 RawJSON（car_condition）里抠出来，见 condition_derive.go。
	TirePressureBar     float64
	MaintenanceDaysLeft int
	MaintenanceKmLeft   int
	CapturedAt          time.Time
	RawJSON             string
	// Source 见 VehicleCondition.Source（"lsp" / "vdp"）。
	Source string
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
