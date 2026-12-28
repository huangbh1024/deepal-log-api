package store_test

import (
	"context"
	"testing"
	"time"

	"github.com/huangbh1024/deepal-log-api/internal/model"
)

func TestSaveVehicleConditionProjectsOntoVehicle(t *testing.T) {
	st := newTestStore(t)
	ctx := context.Background()
	lat, lng := 24.63282, 118.033691
	capturedAt := time.Now().UTC().Truncate(time.Second)
	input := model.IngestConditionInput{
		Soc: 80, RangeKm: 360, OdometerKm: 5330.3, CarStatus: 2,
		Lat: &lat, Lng: &lng, CapturedAt: capturedAt, RawJSON: `{"soc":80}`,
		Source: model.ConditionSourceModule,
	}
	if message := input.Validate(); message != "" {
		t.Fatalf("Validate: %s", message)
	}

	saved, err := st.SaveVehicleCondition(ctx, input)
	if err != nil {
		t.Fatalf("SaveVehicleCondition: %v", err)
	}
	if !saved.CapturedAt.Equal(capturedAt) {
		t.Fatalf("capturedAt = %s, want %s", saved.CapturedAt, capturedAt)
	}

	overview, err := st.EnergyOverview(ctx)
	if err != nil {
		t.Fatalf("EnergyOverview: %v", err)
	}
	if overview.Vehicle.BatteryPercent != 80 || overview.Vehicle.RangeKm != 360 {
		t.Fatalf("vehicle battery/range = %d/%d, want 80/360",
			overview.Vehicle.BatteryPercent, overview.Vehicle.RangeKm)
	}
	if !overview.Vehicle.UpdatedAt.Equal(capturedAt) {
		t.Fatalf("vehicle updatedAt = %s, want %s", overview.Vehicle.UpdatedAt, capturedAt)
	}

	latest, err := st.LatestVehicleCondition(ctx)
	if err != nil {
		t.Fatalf("LatestVehicleCondition: %v", err)
	}
	if latest.Soc != 80 || latest.OdometerKm != 5330.3 || latest.CarStatus != 2 {
		t.Fatalf("latest = %+v", latest)
	}
	if latest.Source != model.ConditionSourceModule {
		t.Fatalf("latest.Source = %q", latest.Source)
	}
	if latest.Lat == nil || *latest.Lat != lat || latest.Lng == nil || *latest.Lng != lng {
		t.Fatalf("latest lat/lng = %v/%v", latest.Lat, latest.Lng)
	}

	// 车睡着时回的是同一条旧快照：不重复插入，也不把 vehicles 的新值盖回去。
	stale := input
	stale.CapturedAt = capturedAt.Add(-time.Hour)
	stale.Soc = 10
	if _, err := st.SaveVehicleCondition(ctx, stale); err != nil {
		t.Fatalf("SaveVehicleCondition(stale): %v", err)
	}
	overview, err = st.EnergyOverview(ctx)
	if err != nil {
		t.Fatalf("EnergyOverview: %v", err)
	}
	if overview.Vehicle.BatteryPercent != 80 {
		t.Fatalf("旧快照把 vehicle.batteryPercent 改成了 %d", overview.Vehicle.BatteryPercent)
	}
	latest, err = st.LatestVehicleCondition(ctx)
	if err != nil || latest.Soc != 80 {
		t.Fatalf("LatestVehicleCondition 应仍是最新快照: %+v, err=%v", latest, err)
	}
}
