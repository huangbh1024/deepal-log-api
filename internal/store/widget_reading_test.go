package store_test

import (
	"context"
	"testing"
	"time"

	"github.com/huangbh1024/deepal-log-api/internal/model"
)

func TestSaveWidgetReadingProjectsOntoVehicle(t *testing.T) {
	st := newTestStore(t)
	ctx := context.Background()

	yesterdayKm := 5.6
	yesterdayKwh := 14.8
	capturedAt := time.Now().UTC().Truncate(time.Second)
	saved, err := st.SaveWidgetReading(ctx, model.WidgetReadingInput{
		BatteryPercent:       76,
		RangeKm:              343,
		StatusText:           "站岗中",
		YesterdayKm:          &yesterdayKm,
		YesterdayKwhPer100Km: &yesterdayKwh,
		CapturedAt:           capturedAt,
	})
	if err != nil {
		t.Fatalf("SaveWidgetReading: %v", err)
	}
	if saved.BatteryPercent != 76 || saved.RangeKm != 343 || saved.StatusText != "站岗中" {
		t.Fatalf("unexpected saved reading: %+v", saved)
	}
	if saved.YesterdayKm == nil || *saved.YesterdayKm != yesterdayKm {
		t.Fatalf("YesterdayKm = %v", saved.YesterdayKm)
	}
	if saved.YesterdayFuelLPer100Km != nil {
		t.Fatalf("YesterdayFuelLPer100Km = %v, want nil", *saved.YesterdayFuelLPer100Km)
	}

	latest, err := st.LatestWidgetReading(ctx)
	if err != nil {
		t.Fatalf("LatestWidgetReading: %v", err)
	}
	if latest.CapturedAt != capturedAt || latest.StatusText != "站岗中" {
		t.Fatalf("unexpected latest reading: %+v", latest)
	}

	overview, err := st.EnergyOverview(ctx)
	if err != nil {
		t.Fatalf("EnergyOverview: %v", err)
	}
	if overview.Vehicle.BatteryPercent != 76 || overview.Vehicle.RangeKm != 343 {
		t.Fatalf("vehicle projection not updated: %+v", overview.Vehicle)
	}
}

func TestSaveWidgetReadingIgnoresStaleCapture(t *testing.T) {
	st := newTestStore(t)
	ctx := context.Background()

	newer := time.Now().UTC().Truncate(time.Second)
	older := newer.Add(-24 * time.Hour)
	if _, err := st.SaveWidgetReading(ctx, model.WidgetReadingInput{
		BatteryPercent: 76, RangeKm: 343, CapturedAt: newer,
	}); err != nil {
		t.Fatalf("SaveWidgetReading(newer): %v", err)
	}
	if _, err := st.SaveWidgetReading(ctx, model.WidgetReadingInput{
		BatteryPercent: 10, RangeKm: 40, CapturedAt: older,
	}); err != nil {
		t.Fatalf("SaveWidgetReading(older): %v", err)
	}

	latest, err := st.LatestWidgetReading(ctx)
	if err != nil {
		t.Fatalf("LatestWidgetReading: %v", err)
	}
	if latest.BatteryPercent != 76 || latest.RangeKm != 343 {
		t.Fatalf("stale reading must not overwrite newer: %+v", latest)
	}
}
