package model

import "testing"

func intPtr(value int) *int {
	return &value
}

func TestNewRecordInputValidate(t *testing.T) {
	cases := []struct {
		name  string
		input NewRecordInput
		want  string
	}{
		{"valid charge", NewRecordInput{Type: "charge", Kwh: 54.2, CostCents: 6840}, ""},
		{"valid parking without kwh", NewRecordInput{Type: "parking", CostCents: 2400}, ""},
		{"trimmed station", NewRecordInput{Type: "charge", Station: "  南山科技园超充站  ", Kwh: 54.2, CostCents: 6840}, ""},
		{"charge needs kwh", NewRecordInput{Type: "charge", CostCents: 6840}, "请填写有效的充电量"},
		{"cost must be positive", NewRecordInput{Type: "parking", CostCents: 0}, "请填写有效的实付金额"},
		{"unknown type", NewRecordInput{Type: "fuel", CostCents: 100}, "type 必须是 charge / parking / maintenance / toll 之一"},
		{"non charge kwh must be zero", NewRecordInput{Type: "parking", Kwh: 3, CostCents: 100}, "非充电类型的 kwh 必须为 0"},
		{"negative kwh", NewRecordInput{Type: "charge", Kwh: -1, CostCents: 100}, "充电量不能为负数"},
		{"bad unit price", NewRecordInput{Type: "charge", Kwh: 1, CostCents: 100, UnitPriceCentsPerKwh: intPtr(0)}, "单价必须大于 0"},
		{"bad odometer", NewRecordInput{Type: "parking", CostCents: 100, OdometerKm: intPtr(-5)}, "当前总里程必须大于 0"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.input.Validate(); got != tc.want {
				t.Fatalf("Validate() = %q, want %q", got, tc.want)
			}
		})
	}
}
