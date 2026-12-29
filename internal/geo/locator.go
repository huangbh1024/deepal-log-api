package geo

import (
	"context"
	"log/slog"
	"math"
	"strconv"
	"sync"
	"time"
)

const (
	locationCacheTTL    = 24 * time.Hour
	locationLookupLimit = 8 * time.Second
	locationStoreLimit  = 5 * time.Second
	locationQueueSize   = 16
)

// LocationUpdater 是车况写入后触发的异步位置更新入口。
type LocationUpdater interface {
	Enqueue(lat, lng float64)
}

// LocationStore 是 Locator 需要的存储能力。
type LocationStore interface {
	UpdateVehicleLocation(ctx context.Context, location string) error
}

type locationJob struct {
	key      string
	lat, lng float64
}

type cacheEntry struct {
	expiresAt time.Time
}

// Locator 异步把车辆经纬度转成城市位置并更新 vehicles.location。
type Locator struct {
	store    LocationStore
	geocoder Geocoder
	logger   *slog.Logger
	jobs     chan locationJob
	now      func() time.Time
	mu       sync.Mutex
	cache    map[string]cacheEntry
}

var _ LocationUpdater = (*Locator)(nil)

// NewLocator 创建位置更新器；调用方需要另起 goroutine 执行 Run。
func NewLocator(store LocationStore, geocoder Geocoder, logger *slog.Logger) *Locator {
	if logger == nil {
		logger = slog.Default()
	}
	return &Locator{
		store:    store,
		geocoder: geocoder,
		logger:   logger,
		jobs:     make(chan locationJob, locationQueueSize),
		now:      time.Now,
		cache:    make(map[string]cacheEntry),
	}
}

// Enqueue 非阻塞提交一次位置解析；同一约 1km 网格 24 小时内只请求一次高德。
func (l *Locator) Enqueue(lat, lng float64) {
	if l == nil || l.store == nil || l.geocoder == nil || !validCoordinates(lat, lng) {
		return
	}
	key := cellKey(lat, lng)
	l.mu.Lock()
	entry, ok := l.cache[key]
	l.mu.Unlock()
	if ok && l.now().Before(entry.expiresAt) {
		return
	}
	select {
	case l.jobs <- locationJob{key: key, lat: lat, lng: lng}:
	default:
		l.logger.Warn("逆地理编码队列已满，跳过本次位置更新")
	}
}

// Run 消费位置任务，直到 ctx 结束。
func (l *Locator) Run(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case job := <-l.jobs:
			l.process(ctx, job)
		}
	}
}

func (l *Locator) process(ctx context.Context, job locationJob) {
	l.mu.Lock()
	if entry, ok := l.cache[job.key]; ok && l.now().Before(entry.expiresAt) {
		l.mu.Unlock()
		return
	}
	l.mu.Unlock()

	lookupCtx, cancelLookup := context.WithTimeout(ctx, locationLookupLimit)
	loc, err := l.geocoder.Reverse(lookupCtx, job.lat, job.lng)
	cancelLookup()
	if err != nil {
		if ctx.Err() == nil {
			l.logger.Warn("逆地理编码失败", "error", err)
		}
		return
	}
	if loc == nil || loc.Display == "" {
		if ctx.Err() == nil {
			l.logger.Warn("逆地理编码失败: 没有返回可用位置")
		}
		return
	}

	storeCtx, cancelStore := context.WithTimeout(ctx, locationStoreLimit)
	err = l.store.UpdateVehicleLocation(storeCtx, loc.Display)
	cancelStore()
	if err != nil {
		if ctx.Err() == nil {
			l.logger.Warn("更新车辆位置失败", "error", err)
		}
		return
	}

	l.mu.Lock()
	l.cache[job.key] = cacheEntry{expiresAt: l.now().Add(locationCacheTTL)}
	l.mu.Unlock()
	l.logger.Info("车辆位置已更新", "location", loc.Display)
}

func cellKey(lat, lng float64) string {
	// 约 1.1km 网格（0.01°）对城市/区县级展示足够，也能明显降低高德调用量。
	return cellCoord(lat) + "," + cellCoord(lng)
}

func cellCoord(value float64) string {
	return strconv.FormatFloat(math.Round(value*100)/100, 'f', 2, 64)
}
