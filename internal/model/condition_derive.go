package model

import (
	"encoding/json"
	"math"
	"strconv"
	"strings"
)

// tyrePressureParams 是 car_condition 里四个轮子的胎压字段（单位 kPa）。
var tyrePressureParams = []string{"lfTyrePressure", "rfTyrePressure", "lrTyrePressure", "rrTyrePressure"}

// DeriveConditionFields 从 car_condition 的原始 JSON（raw）里抠出 App 要展示的车况字段：
//   - tirePressureBar：四轮胎压平均，kPa → bar，保留两位小数
//   - maintenanceDaysLeft：保养剩余天数（leaveMaintainDay）
//   - maintenanceKmLeft：保养剩余里程（maintainMileageRemaind）
//
// 车机没给（缺字段或值为 0）时返回 0，表示「不知道」，由调用方决定要不要覆盖库里的旧值。
func DeriveConditionFields(rawJSON string) (tirePressureBar float64, maintenanceDaysLeft int, maintenanceKmLeft int) {
	if strings.TrimSpace(rawJSON) == "" {
		return 0, 0, 0
	}
	var params map[string]json.RawMessage
	if err := json.Unmarshal([]byte(rawJSON), &params); err != nil {
		return 0, 0, 0
	}

	var sum float64
	var count int
	for _, key := range tyrePressureParams {
		if value, ok := conditionNumber(params, key); ok && value > 0 {
			sum += value
			count++
		}
	}
	if count > 0 {
		tirePressureBar = math.Round(sum/float64(count)/100*100) / 100
	}

	if value, ok := conditionNumber(params, "leaveMaintainDay"); ok && value > 0 {
		maintenanceDaysLeft = int(math.Round(value))
	}
	if value, ok := conditionNumber(params, "maintainMileageRemaind"); ok && value > 0 {
		maintenanceKmLeft = int(math.Round(value))
	}
	return tirePressureBar, maintenanceDaysLeft, maintenanceKmLeft
}

// FillDerived 用 RawJSON（car_condition 原文）补上 App 要展示的车况字段。
func (in *IngestConditionInput) FillDerived() {
	in.TirePressureBar, in.MaintenanceDaysLeft, in.MaintenanceKmLeft = DeriveConditionFields(in.RawJSON)
}

// conditionNumber 读 car_condition 里的数值字段（多数是 float，少数是字符串形式的数字）。
func conditionNumber(params map[string]json.RawMessage, key string) (float64, bool) {
	raw, ok := params[key]
	if !ok {
		return 0, false
	}
	var value float64
	if err := json.Unmarshal(raw, &value); err == nil {
		return value, true
	}
	var text string
	if err := json.Unmarshal(raw, &text); err == nil {
		if parsed, err := strconv.ParseFloat(strings.TrimSpace(text), 64); err == nil {
			return parsed, true
		}
	}
	return 0, false
}
