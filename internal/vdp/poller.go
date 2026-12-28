package vdp

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/huangbh1024/deepal-log-api/internal/model"
	"github.com/huangbh1024/deepal-log-api/internal/store"
)

// Poller 定时直连 VDP（MQTT）拉实时车况并写库 —— 手机不在线（深蓝 App 被杀）时也能拿到数据。
type Poller struct {
	store    *store.Store
	logger   *slog.Logger
	interval time.Duration
}

// NewPoller 创建轮询器；interval 由 DEEPAL_VDP_POLL_INTERVAL 决定。
func NewPoller(st *store.Store, logger *slog.Logger, interval time.Duration) *Poller {
	return &Poller{store: st, logger: logger, interval: interval}
}

const pollerFirstDelay = 5 * time.Second

// Run 阻塞运行直到 ctx 结束：启动 5 秒后先拉一次，之后每 interval 一次。
func (p *Poller) Run(ctx context.Context) {
	p.logger.Info("VDP 轮询已启动", "interval", p.interval.String())

	first := time.NewTimer(pollerFirstDelay)
	select {
	case <-ctx.Done():
		first.Stop()
		return
	case <-first.C:
	}
	p.PollOnce(ctx)

	ticker := time.NewTicker(p.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			p.PollOnce(ctx)
		}
	}
}

// PollOnce 拉一轮：读凭据 → 直连 MQTT → 解密 car_condition → 写库。
func (p *Poller) PollOnce(ctx context.Context) {
	creds, err := p.store.VehicleCredentials(ctx)
	if errors.Is(err, store.ErrNotFound) {
		p.logger.Info("VDP 轮询跳过：还没上传直连凭据（POST /api/vehicle/credentials）")
		return
	}
	if err != nil {
		p.logger.Error("VDP 轮询：读凭据失败", "error", err)
		return
	}

	// 深蓝 App 在线（最近刚上报过）时让位：别去抢那条唯一的 MQTT 连接。
	if latest, err := p.store.LatestVehicleCondition(ctx); err == nil &&
		latest.Source == model.ConditionSourceModule &&
		time.Since(latest.ReceivedAt) < 2*p.interval {
		p.logger.Info("VDP 轮询跳过：深蓝 App 最近刚上报过", "lastReportAt", latest.ReceivedAt.Format(time.RFC3339))
		return
	}

	pollCtx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	started := time.Now()
	input, err := PollOnce(pollCtx, *creds)
	if err != nil {
		p.logger.Warn("VDP 轮询失败", "error", err, "cost", time.Since(started).Round(time.Millisecond).String())
		return
	}
	saved, err := p.store.SaveVehicleCondition(ctx, *input)
	if err != nil {
		p.logger.Error("VDP 轮询结果入库失败", "error", err)
		return
	}
	p.logger.Info("VDP 轮询成功",
		"soc", saved.Soc,
		"rangeKm", saved.RangeKm,
		"odometerKm", saved.OdometerKm,
		"carStatus", saved.CarStatus,
		"capturedAt", saved.CapturedAt.Format(time.RFC3339),
		"cost", time.Since(started).Round(time.Millisecond).String())
}
