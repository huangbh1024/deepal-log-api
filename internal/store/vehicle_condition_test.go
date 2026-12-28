package store_test

import (
	"context"
	"testing"
	"time"

	"github.com/huangbh1024/deepal-log-api/internal/model"
)

func TestSaveVehicleConditionProjectsAppFields(t *testing.T) {
	st := newTestStore(t)
	ctx := context.Background()
	capturedAt := time.Now().UTC().Truncate(time.Second)
	input := model.IngestConditionInput{
		Soc: 80, RangeKm: 360, OdometerKm: 5330.3, CarStatus: 2,
		TirePressureBar: 2.71, MaintenanceDaysLeft: 12, MaintenanceKmLeft: 3400,
		CapturedAt: capturedAt, RawJSON: `{"soc":80}`, Source: model.ConditionSourceVDP,
	}
	saved, err := st.SaveVehicleCondition(ctx, input)
	if err != nil {
		t.Fatalf("SaveVehicleCondition: %v", err)
	}
	if saved.TirePressureBar != 2.71 || saved.MaintenanceDaysLeft != 12 || saved.MaintenanceKmLeft != 3400 {
		t.Fatalf("saved 少了 App 字段: %+v", saved)
	}

	// App 的 /api/energy/overview：胎压走 quickMetrics.tirePressureBar，保养走 vehicle.* / nextMaintenanceKm。
	overview, err := st.EnergyOverview(ctx)
	if err != nil {
		t.Fatalf("EnergyOverview: %v", err)
	}
	if overview.QuickMetrics.TirePressureBar != 2.71 {
		t.Fatalf("quickMetrics.tirePressureBar = %v, want 2.71", overview.QuickMetrics.TirePressureBar)
	}
	if overview.Vehicle.MaintenanceDaysLeft != 12 || overview.Vehicle.MaintenanceKmLeft != 3400 {
		t.Fatalf("vehicle 保养 = %d 天 / %d km, want 12 / 3400",
			overview.Vehicle.MaintenanceDaysLeft, overview.Vehicle.MaintenanceKmLeft)
	}
	if overview.QuickMetrics.NextMaintenanceKm != 3400 {
		t.Fatalf("quickMetrics.nextMaintenanceKm = %d, want 3400", overview.QuickMetrics.NextMaintenanceKm)
	}

	latest, err := st.LatestVehicleCondition(ctx)
	if err != nil {
		t.Fatalf("LatestVehicleCondition: %v", err)
	}
	if latest.TirePressureBar != 2.71 || latest.MaintenanceDaysLeft != 12 || latest.MaintenanceKmLeft != 3400 {
		t.Fatalf("latest 少了 App 字段: %+v", latest)
	}

	// 车机没给（值为 0）时不覆盖库里的旧值。
	second := input
	second.CapturedAt = capturedAt.Add(time.Minute)
	second.TirePressureBar, second.MaintenanceDaysLeft, second.MaintenanceKmLeft = 0, 0, 0
	if _, err := st.SaveVehicleCondition(ctx, second); err != nil {
		t.Fatalf("SaveVehicleCondition(second): %v", err)
	}
	overview, err = st.EnergyOverview(ctx)
	if err != nil {
		t.Fatalf("EnergyOverview: %v", err)
	}
	if overview.QuickMetrics.TirePressureBar != 2.71 || overview.Vehicle.MaintenanceDaysLeft != 12 ||
		overview.Vehicle.MaintenanceKmLeft != 3400 || overview.QuickMetrics.NextMaintenanceKm != 3400 {
		t.Fatalf("0 值把旧值冲掉了: %+v / %+v", overview.Vehicle, overview.QuickMetrics)
	}
}

func TestSaveVehicleConditionRefreshesReceivedAt(t *testing.T) {
	st := newTestStore(t)
	ctx := context.Background()
	// 同一条快照（captured_at 相同）会被手机上报和服务端轮询反复写；received_at 必须跟着刷新，
	// 否则 VDP Poller 的「手机最近刚上报过就让位」会一直算成很久以前。
	capturedAt := time.Now().UTC().Truncate(time.Second).Add(-2 * time.Hour)
	input := model.IngestConditionInput{
		Soc: 80, RangeKm: 360, OdometerKm: 5330.3, CarStatus: 2,
		CapturedAt: capturedAt, RawJSON: `{"soc":80}`, Source: model.ConditionSourceModule,
	}
	first, err := st.SaveVehicleCondition(ctx, input)
	if err != nil {
		t.Fatalf("SaveVehicleCondition: %v", err)
	}
	time.Sleep(1100 * time.Millisecond)

	again := input
	again.Source = model.ConditionSourceVDP
	if _, err := st.SaveVehicleCondition(ctx, again); err != nil {
		t.Fatalf("SaveVehicleCondition(again): %v", err)
	}

	latest, err := st.LatestVehicleCondition(ctx)
	if err != nil {
		t.Fatalf("LatestVehicleCondition: %v", err)
	}
	if latest.Source != model.ConditionSourceVDP {
		t.Fatalf("latest.Source = %q, want %q", latest.Source, model.ConditionSourceVDP)
	}
	if !latest.ReceivedAt.After(first.ReceivedAt) {
		t.Fatalf("receivedAt 没刷新：first=%s latest=%s", first.ReceivedAt, latest.ReceivedAt)
	}
	if !latest.CapturedAt.Equal(capturedAt) {
		t.Fatalf("capturedAt = %s, want %s", latest.CapturedAt, capturedAt)
	}
}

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
