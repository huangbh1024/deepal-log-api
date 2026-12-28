package store_test

import (
	"context"
	"errors"
	"testing"

	"github.com/huangbh1024/deepal-log-api/internal/model"
	"github.com/huangbh1024/deepal-log-api/internal/store"
)

func TestVehicleCredentialsRoundTrip(t *testing.T) {
	st := newTestStore(t)
	ctx := context.Background()

	if _, err := st.VehicleCredentials(ctx); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("还没上传凭据时应该 ErrNotFound，实际 %v", err)
	}

	creds := model.VehicleCredentials{
		VcsToken: "vcs-1", CarID: "car-1", TboxDeviceID: "tbox-1", DeviceID: "dev-1",
	}
	if message := creds.Validate(); message != "" {
		t.Fatalf("Validate: %s", message)
	}
	if err := st.SaveVehicleCredentials(ctx, creds); err != nil {
		t.Fatalf("SaveVehicleCredentials: %v", err)
	}
	got, err := st.VehicleCredentials(ctx)
	if err != nil {
		t.Fatalf("VehicleCredentials: %v", err)
	}
	if *got != creds {
		t.Fatalf("got %+v, want %+v", *got, creds)
	}

	creds.VcsToken = "vcs-2"
	if err := st.SaveVehicleCredentials(ctx, creds); err != nil {
		t.Fatalf("SaveVehicleCredentials(覆盖): %v", err)
	}
	got, err = st.VehicleCredentials(ctx)
	if err != nil || got.VcsToken != "vcs-2" {
		t.Fatalf("覆盖后 = %+v, err=%v", got, err)
	}
}
