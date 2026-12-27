package httpapi

import (
	"net/http"
	"strings"
	"time"
)

// handleBillsOverview 处理 GET /api/bills/overview?month=YYYY-MM。
func (s *Server) handleBillsOverview(w http.ResponseWriter, r *http.Request) {
	month, ok := parseMonthQuery(r.URL.Query().Get("month"), time.Now())
	if !ok {
		writeError(w, http.StatusBadRequest, codeInvalidRequest, "month 参数格式应为 YYYY-MM，例如 2026-06")
		return
	}
	overview, err := s.store.BillsOverview(r.Context(), month)
	if err != nil {
		s.fail(w, "bills overview", err)
		return
	}
	writeJSON(w, http.StatusOK, overview)
}

// parseMonthQuery 解析 YYYY-MM；缺省取 now 所在月（当月 1 号）。
func parseMonthQuery(raw string, now time.Time) (time.Time, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location()), true
	}
	month, err := time.ParseInLocation("2006-01", raw, now.Location())
	if err != nil {
		return time.Time{}, false
	}
	return month, true
}
