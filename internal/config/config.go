// Package config 负责从环境变量加载服务配置。
package config

import (
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	defaultAddr = ":8080"
	// 本地开发默认连到本仓库 my.ini 配置的 MySQL（root 口令见 scripts/setup-mysql-autostart.ps1）。
	defaultDSN = "root@tcp(127.0.0.1:3306)/deepal_log?parseTime=true&loc=UTC&charset=utf8mb4"
)

// Config 是服务运行所需的全部配置。
type Config struct {
	// Addr 是 HTTP 监听地址，对应环境变量 DEEPAL_ADDR。
	Addr string
	// DSN 是 MySQL 连接串，对应环境变量 DEEPAL_DSN。
	DSN string
	// AutoSeed 控制启动时是否在空库里写入演示数据，对应环境变量 DEEPAL_AUTO_SEED。
	AutoSeed bool
	// AmapKey 是高德 Web 服务 key，对应环境变量 DEEPAL_AMAP_KEY。
	// 为空时关闭逆地理编码（不更新 vehicles.location）。注意：小组件路线没有经纬度来源，
	// 目前配置了也不会触发。
	AmapKey string
	// LogLevel 是日志级别，对应环境变量 DEEPAL_LOG_LEVEL。
	LogLevel slog.Level
	// ShutdownTimeout 是优雅停机的等待时间。
	ShutdownTimeout time.Duration
}

// Load 读取环境变量并返回配置；所有变量都有可用的本地开发默认值。
func Load() (Config, error) {
	cfg := Config{
		Addr:            getenv("DEEPAL_ADDR", defaultAddr),
		DSN:             getenv("DEEPAL_DSN", defaultDSN),
		AutoSeed:        true,
		AmapKey:         getenv("DEEPAL_AMAP_KEY", ""),
		LogLevel:        slog.LevelInfo,
		ShutdownTimeout: 10 * time.Second,
	}

	if raw, ok := os.LookupEnv("DEEPAL_AUTO_SEED"); ok {
		value, err := strconv.ParseBool(strings.TrimSpace(raw))
		if err != nil {
			return Config{}, fmt.Errorf("DEEPAL_AUTO_SEED 必须是布尔值: %w", err)
		}
		cfg.AutoSeed = value
	}

	if raw := strings.TrimSpace(os.Getenv("DEEPAL_LOG_LEVEL")); raw != "" {
		switch strings.ToLower(raw) {
		case "debug":
			cfg.LogLevel = slog.LevelDebug
		case "info":
			cfg.LogLevel = slog.LevelInfo
		case "warn", "warning":
			cfg.LogLevel = slog.LevelWarn
		case "error":
			cfg.LogLevel = slog.LevelError
		default:
			return Config{}, fmt.Errorf("DEEPAL_LOG_LEVEL 不支持 %q（可选 debug/info/warn/error）", raw)
		}
	}

	if cfg.Addr == "" {
		return Config{}, fmt.Errorf("DEEPAL_ADDR 不能为空")
	}
	if cfg.DSN == "" {
		return Config{}, fmt.Errorf("DEEPAL_DSN 不能为空")
	}
	return cfg, nil
}

func getenv(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}
