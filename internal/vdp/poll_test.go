package vdp

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/huangbh1024/deepal-log-api/internal/model"
)

func TestBuildConditionInputMapsCarCondition(t *testing.T) {
	params := map[string]json.RawMessage{
		"soc":               json.RawMessage("80.0"),
		"remainedPowerMile": json.RawMessage("360.0"),
		"totalOdometer":     json.RawMessage("5330.3"),
		"carStatus":         json.RawMessage("2.0"),
		"lat":               json.RawMessage("24.63282"),
		"lng":               json.RawMessage("118.033691"),
		"latestDate":        json.RawMessage(`"2026-12-28 21:53:40"`),
		"driverDoor":        json.RawMessage("0"),
	}
	input, err := buildConditionInput(params)
	if err != nil {
		t.Fatalf("buildConditionInput: %v", err)
	}
	if input.Soc != 80 || input.RangeKm != 360 || input.OdometerKm != 5330.3 || input.CarStatus != 2 {
		t.Fatalf("input = %+v", input)
	}
	if input.Lat == nil || *input.Lat != 24.63282 || input.Lng == nil || *input.Lng != 118.033691 {
		t.Fatalf("lat/lng = %v/%v", input.Lat, input.Lng)
	}
	if want := time.Date(2026, 12, 28, 13, 53, 40, 0, time.UTC); !input.CapturedAt.Equal(want) {
		t.Fatalf("capturedAt = %s, want %s", input.CapturedAt, want)
	}
	if input.Source != model.ConditionSourceVDP {
		t.Fatalf("source = %q", input.Source)
	}
	if !strings.Contains(input.RawJSON, `"driverDoor":0`) {
		t.Fatalf("raw = %s", input.RawJSON)
	}
	if message := input.Validate(); message != "" {
		t.Fatalf("Validate: %s", message)
	}
}

func TestBuildConditionInputRequiresSoc(t *testing.T) {
	if _, err := buildConditionInput(map[string]json.RawMessage{}); err == nil {
		t.Fatal("没有 soc 应该报错")
	}
}

func TestParseVehicleTime(t *testing.T) {
	got := parseVehicleTime("2026-12-28 21:53:40")
	if want := time.Date(2026, 12, 28, 13, 53, 40, 0, time.UTC); !got.Equal(want) {
		t.Fatalf("parseVehicleTime = %s, want %s", got, want)
	}
	if !parseVehicleTime("not a date").IsZero() {
		t.Fatal("非法时间应该返回零值")
	}
}
