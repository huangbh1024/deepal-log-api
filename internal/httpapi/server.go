// Package httpapi 实现 deepal-log 客户端契约里的全部 HTTP 接口。
package httpapi

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/huangbh1024/deepal-log-api/internal/ocr"
	"github.com/huangbh1024/deepal-log-api/internal/store"
	"github.com/huangbh1024/deepal-log-api/internal/widgetpack"
)

// Server 承载全部 HTTP 接口。
type Server struct {
	store  *store.Store
	ocr    ocr.Recognizer
	logger *slog.Logger
	routes []route
}

type route struct {
	method  string
	path    string
	handler http.HandlerFunc
}

// New 组装路由与中间件，返回可直接挂到 http.Server 的 Handler。
func New(st *store.Store, recognizer ocr.Recognizer, logger *slog.Logger) http.Handler {
	s := &Server{store: st, ocr: recognizer, logger: logger}
	s.routes = s.buildRoutes()

	var handler http.Handler = s
	handler = withCORS(handler)
	handler = withRequestLog(logger, handler)
	handler = withRecovery(logger, handler)
	return handler
}

func (s *Server) buildRoutes() []route {
	routes := []route{
		{http.MethodGet, "/healthz", s.handleHealth},
		{http.MethodGet, "/api/energy/overview", s.handleEnergyOverview},
		{http.MethodGet, "/api/bills/overview", s.handleBillsOverview},
		{http.MethodGet, "/api/stats/overview", s.handleStatsOverview},
		{http.MethodGet, "/api/profile/overview", s.handleProfileOverview},
		{http.MethodPost, "/api/records", s.handleCreateRecord},
		{http.MethodPost, "/api/ocr/receipt", s.handleOcrReceipt},
		{http.MethodPatch, "/api/profile/preferences", s.handleUpdatePreferences},
		{http.MethodGet, "/api/notifications", s.handleNotifications},
		{http.MethodGet, "/api/vehicles", s.handleVehicles},
		{http.MethodGet, "/api/records", s.handleListRecords},
		{http.MethodGet, "/api/widget-packs", s.handleWidgetPacks},
		{http.MethodPost, "/api/vehicle/widget-reading", s.handleSaveWidgetReading},
		{http.MethodGet, "/api/vehicle/widget-reading", s.handleLatestWidgetReading},
	}
	for _, id := range widgetpack.IDs() {
		routes = append(routes, route{http.MethodGet, "/api/widget-packs/" + id, s.handleWidgetPack})
	}
	return routes
}

// ServeHTTP 按「路径 → 方法」分发请求；未命中时返回统一 JSON 错误体。
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	allowed := make([]string, 0, 2)
	for _, rt := range s.routes {
		if rt.path != r.URL.Path {
			continue
		}
		if rt.method == r.Method || (rt.method == http.MethodGet && r.Method == http.MethodHead) {
			rt.handler(w, r)
			return
		}
		allowed = append(allowed, rt.method)
	}

	if len(allowed) > 0 {
		sort.Strings(allowed)
		w.Header().Set("Allow", strings.Join(allowed, ", "))
		writeError(w, http.StatusMethodNotAllowed, codeMethodNotAllowed, "该接口不支持 "+r.Method+" 方法")
		return
	}
	writeError(w, http.StatusNotFound, codeNotFound, "接口不存在")
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := s.store.Ping(ctx); err != nil {
		s.logger.Error("健康检查失败", "error", err)
		writeError(w, http.StatusServiceUnavailable, codeServiceUnavailable, "数据库暂时不可用")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// fail 把 store 层错误映射为统一的 JSON 错误响应。
func (s *Server) fail(w http.ResponseWriter, operation string, err error) {
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, codeNotFound, "数据尚未初始化，请先准备演示数据")
		return
	}
	s.logger.Error("处理请求失败", "operation", operation, "error", err)
	writeError(w, http.StatusInternalServerError, codeInternalError, "服务内部错误，请稍后重试")
}
