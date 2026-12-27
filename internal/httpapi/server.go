// Package httpapi 实现 deepal-log 客户端契约里的全部 HTTP 接口。
package httpapi

import (
	"log/slog"
	"net/http"
	"sort"
	"strings"
)

// Server 承载全部 HTTP 接口。
type Server struct {
	logger *slog.Logger
	routes []route
}

type route struct {
	method  string
	path    string
	handler http.HandlerFunc
}

// New 组装路由与中间件，返回可直接挂到 http.Server 的 Handler。
func New(logger *slog.Logger) http.Handler {
	s := &Server{logger: logger}
	s.routes = s.buildRoutes()

	var handler http.Handler = s
	handler = withCORS(handler)
	handler = withRequestLog(logger, handler)
	handler = withRecovery(logger, handler)
	return handler
}

func (s *Server) buildRoutes() []route {
	return []route{
		{http.MethodGet, "/healthz", s.handleHealth},
	}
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
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
