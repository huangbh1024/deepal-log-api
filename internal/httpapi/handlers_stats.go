package httpapi

import "net/http"

// handleStatsOverview 处理 GET /api/stats/overview。
func (s *Server) handleStatsOverview(w http.ResponseWriter, r *http.Request) {
	overview, err := s.store.StatsOverview(r.Context())
	if err != nil {
		s.fail(w, "stats overview", err)
		return
	}
	writeJSON(w, http.StatusOK, overview)
}
