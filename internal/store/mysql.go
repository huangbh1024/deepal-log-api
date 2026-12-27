package store

import (
	"context"
	"database/sql"
	"fmt"
	"regexp"
	"time"

	"github.com/go-sql-driver/mysql"
)

const defaultDatabase = "deepal_log"

var databaseNamePattern = regexp.MustCompile(`^[A-Za-z0-9_]+$`)

// Open 连接 MySQL：
//  1. 先不带库名连接，库不存在时自动创建（CREATE DATABASE IF NOT EXISTS）；
//  2. 再用带库名的 DSN 建立业务连接池，并强制 parseTime / UTC / multiStatements。
//
// DSN 形如 user:pass@tcp(127.0.0.1:3306)/deepal_log?charset=utf8mb4。
// 其中 parseTime、loc、multiStatements 由本函数统一设置，无需在 DSN 里手写。
func Open(ctx context.Context, rawDSN string) (*sql.DB, error) {
	cfg, err := mysql.ParseDSN(rawDSN)
	if err != nil {
		return nil, fmt.Errorf("解析 DEEPAL_DSN 失败: %w", err)
	}
	if cfg.DBName == "" {
		cfg.DBName = defaultDatabase
	}
	if !databaseNamePattern.MatchString(cfg.DBName) {
		return nil, fmt.Errorf("数据库名 %q 只允许字母、数字和下划线", cfg.DBName)
	}

	adminCfg := cfg.Clone()
	adminCfg.DBName = ""
	adminDB, err := sql.Open("mysql", adminCfg.FormatDSN())
	if err != nil {
		return nil, fmt.Errorf("打开 MySQL 连接: %w", err)
	}
	defer adminDB.Close()

	pingCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if err := adminDB.PingContext(pingCtx); err != nil {
		return nil, fmt.Errorf("连接 MySQL 失败（请先按 README 启动本地 MySQL）: %w", err)
	}
	createSQL := "CREATE DATABASE IF NOT EXISTS `" + cfg.DBName + "` CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci"
	if _, err := adminDB.ExecContext(ctx, createSQL); err != nil {
		return nil, fmt.Errorf("创建数据库 %s 失败: %w", cfg.DBName, err)
	}

	cfg.ParseTime = true
	cfg.Loc = time.UTC
	cfg.MultiStatements = true

	db, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		return nil, fmt.Errorf("打开数据库 %s: %w", cfg.DBName, err)
	}
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(30 * time.Minute)
	if err := db.PingContext(pingCtx); err != nil {
		db.Close()
		return nil, fmt.Errorf("连接数据库 %s 失败: %w", cfg.DBName, err)
	}
	return db, nil
}
