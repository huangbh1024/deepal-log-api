package model

import "testing"

func TestWidgetReadingInputValidate(t *testing.T) {
	negative := -1.0
	valid := WidgetReadingInput{BatteryPercent: 76, RangeKm: 343}
	if msg := valid.Validate(); msg != "" {
		t.Fatalf("valid input rejected: %s", msg)
	}

	cases := []struct {
		name  string
		input WidgetReadingInput
		want  string
	}{
		{"soc too low", WidgetReadingInput{BatteryPercent: -1}, "batteryPercent 必须在 0~100 之间"},
		{"soc too high", WidgetReadingInput{BatteryPercent: 101}, "batteryPercent 必须在 0~100 之间"},
		{"negative range", WidgetReadingInput{BatteryPercent: 50, RangeKm: -1}, "rangeKm 不能为负数"},
		{"negative yesterday km", WidgetReadingInput{BatteryPercent: 50, YesterdayKm: &negative}, "yesterdayKm 不能为负数"},
		{"negative consumption", WidgetReadingInput{BatteryPercent: 50, YesterdayKwhPer100Km: &negative}, "yesterdayKwhPer100Km 不能为负数"},
		{"negative fuel consumption", WidgetReadingInput{BatteryPercent: 50, YesterdayFuelLPer100Km: &negative}, "yesterdayFuelLPer100Km 不能为负数"},
	}
	for _, tc := range cases {
		if got := tc.input.Validate(); got != tc.want {
			t.Fatalf("%s: Validate() = %q, want %q", tc.name, got, tc.want)
		}
	}
}
