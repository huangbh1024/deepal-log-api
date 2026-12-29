package geo

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"math"
	"sync"
	"testing"
	"time"
)

type fakeGeocoder struct {
	mu       sync.Mutex
	calls    int
	location *Location
	err      error
}

func (f *fakeGeocoder) Reverse(ctx context.Context, lat, lng float64) (*Location, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	if f.err != nil {
		return nil, f.err
	}
	return f.location, nil
}

func (f *fakeGeocoder) callCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls
}

type fakeLocationStore struct {
	mu        sync.Mutex
	locations []string
}

func (s *fakeLocationStore) UpdateVehicleLocation(ctx context.Context, location string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.locations = append(s.locations, location)
	return nil
}

func (s *fakeLocationStore) snapshot() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.locations...)
}

func newTestLocator(store LocationStore, geocoder Geocoder) *Locator {
	return NewLocator(store, geocoder, slog.New(slog.NewTextHandler(io.Discard, nil)))
}

func TestLocatorRunUpdatesVehicleLocation(t *testing.T) {
	store := &fakeLocationStore{}
	geocoder := &fakeGeocoder{location: &Location{Display: "厦门市湖里区"}}
	locator := newTestLocator(store, geocoder)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		locator.Run(ctx)
		close(done)
	}()

	locator.Enqueue(24.63282, 118.033691)
	waitFor(t, func() bool { return len(store.snapshot()) == 1 })
	if got := store.snapshot()[0]; got != "厦门市湖里区" {
		t.Fatalf("location = %q, want 厦门市湖里区", got)
	}

	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Run 没有随 context 退出")
	}
}

func TestLocatorCachesSameCellForTTL(t *testing.T) {
	store := &fakeLocationStore{}
	geocoder := &fakeGeocoder{location: &Location{Display: "厦门市湖里区"}}
	locator := newTestLocator(store, geocoder)
	base := time.Date(2026, 12, 29, 0, 0, 0, 0, time.UTC)
	locator.now = func() time.Time { return base }

	lat, lng := 24.63282, 118.033691
	locator.process(context.Background(), locationJob{key: cellKey(lat, lng), lat: lat, lng: lng})

	locator.Enqueue(lat, lng)
	locator.Enqueue(24.633, 118.034) // 同一个约 0.01° 网格
	if jobs := len(locator.jobs); jobs != 0 {
		t.Fatalf("缓存命中后仍入队 %d 个任务", jobs)
	}
	if calls := geocoder.callCount(); calls != 1 {
		t.Fatalf("高德调用次数 = %d, want 1", calls)
	}

	locator.now = func() time.Time { return base.Add(locationCacheTTL + time.Second) }
	locator.Enqueue(lat, lng)
	if jobs := len(locator.jobs); jobs != 1 {
		t.Fatalf("缓存过期后应重新入队，jobs = %d", jobs)
	}
}

func TestLocatorGeocoderErrorDoesNotUpdateOrCache(t *testing.T) {
	store := &fakeLocationStore{}
	geocoder := &fakeGeocoder{err: errors.New("network down")}
	locator := newTestLocator(store, geocoder)

	lat, lng := 24.63282, 118.033691
	locator.process(context.Background(), locationJob{key: cellKey(lat, lng), lat: lat, lng: lng})
	if got := store.snapshot(); len(got) != 0 {
		t.Fatalf("失败时不应更新位置: %v", got)
	}
	locator.Enqueue(lat, lng)
	if jobs := len(locator.jobs); jobs != 1 {
		t.Fatalf("失败不应写入缓存，jobs = %d, want 1", jobs)
	}
}

func TestLocatorEnqueueIgnoresInvalidCoordinates(t *testing.T) {
	locator := newTestLocator(&fakeLocationStore{}, &fakeGeocoder{location: &Location{Display: "x"}})
	locator.Enqueue(math.NaN(), 118)
	locator.Enqueue(91, 118)
	locator.Enqueue(24, 181)
	locator.Enqueue(0, 0)
	if jobs := len(locator.jobs); jobs != 0 {
		t.Fatalf("非法坐标不应入队，jobs = %d", jobs)
	}

	var nilLocator *Locator
	nilLocator.Enqueue(24.63282, 118.033691)
}

func waitFor(t *testing.T, condition func() bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if condition() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("等待条件超时")
}
