package store_test

import (
	"context"
	"testing"
)

func TestUpdateVehicleLocationUpdatesEnergyOverview(t *testing.T) {
	st := newTestStore(t)
	ctx := context.Background()
	if err := st.UpdateVehicleLocation(ctx, "厦门市湖里区"); err != nil {
		t.Fatalf("UpdateVehicleLocation: %v", err)
	}
	overview, err := st.EnergyOverview(ctx)
	if err != nil {
		t.Fatalf("EnergyOverview: %v", err)
	}
	if overview.Vehicle.Location != "厦门市湖里区" {
		t.Fatalf("vehicle.location = %q, want 厦门市湖里区", overview.Vehicle.Location)
	}
}
