// Package store 封装 deepal-log-api 的 MySQL 数据访问与演示数据初始化。
package store

import (
	"context"
	"database/sql"
	"errors"
)

// ErrNotFound 表示请求依赖的数据（例如车辆档案）不存在。
var ErrNotFound = errors.New("not found")

// Store 是全部 SQL 查询的入口。
type Store struct {
	db           *sql.DB
	locationHook func(lat, lng float64)
}

// New 基于已连接的 *sql.DB 创建 Store。
func New(db *sql.DB) *Store {
	return &Store{db: db}
}

// SetLocationHook 设置最新车况写入后的位置回调（必须非阻塞）；需在开始并发处理请求前调用。
func (s *Store) SetLocationHook(fn func(lat, lng float64)) {
	s.locationHook = fn
}

// Ping 用于健康检查。
func (s *Store) Ping(ctx context.Context) error {
	return s.db.PingContext(ctx)
}
