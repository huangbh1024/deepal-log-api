// Command server 启动 deepal-log 后端 API 服务。
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/huangbh1024/deepal-log-api/internal/config"
	"github.com/huangbh1024/deepal-log-api/internal/geo"
	"github.com/huangbh1024/deepal-log-api/internal/httpapi"
	"github.com/huangbh1024/deepal-log-api/internal/ocr"
	"github.com/huangbh1024/deepal-log-api/internal/store"
	"github.com/huangbh1024/deepal-log-api/internal/vdp"
)

func main() {
	if err := run(); err != nil {
		slog.Error("deepal-log-api 退出", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: cfg.LogLevel}))
	slog.SetDefault(logger)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := store.Open(ctx, cfg.DSN)
	if err != nil {
		return err
	}
	defer db.Close()

	if err := store.Migrate(ctx, db); err != nil {
		return err
	}
	if cfg.AutoSeed {
		if err := store.SeedDemo(ctx, db); err != nil {
			return err
		}
	}
	logger.Info("数据库就绪", "dsn", "已连接")

	st := store.New(db)
	if cfg.AmapKey != "" {
		locator := geo.NewLocator(st, geo.NewAmapGeocoder(cfg.AmapKey), logger)
		st.SetLocationHook(locator.Enqueue)
		go locator.Run(ctx)
		if latest, err := st.LatestVehicleCondition(ctx); err == nil && latest.Lat != nil && latest.Lng != nil {
			locator.Enqueue(*latest.Lat, *latest.Lng)
		}
		logger.Info("高德逆地理编码已启用")
	} else {
		logger.Info("未配置 DEEPAL_AMAP_KEY，跳过逆地理编码")
	}

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           httpapi.New(st, ocr.DemoRecognizer{}, logger, cfg.IngestKey),
		ReadHeaderTimeout: 10 * time.Second,
	}

	// 服务端直连 VDP(MQTT) 轮询实时车况（手机不在线时也能拿数据）。0 = 关闭。
	if cfg.VDPPollInterval > 0 {
		go vdp.NewPoller(st, logger, cfg.VDPPollInterval).Run(ctx)
	}

	errCh := make(chan error, 1)
	go func() { errCh <- srv.ListenAndServe() }()
	logger.Info("deepal-log-api 启动", "addr", cfg.Addr)

	select {
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		logger.Info("收到退出信号，正在优雅停机")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
		defer cancel()
		return srv.Shutdown(shutdownCtx)
	}
}
