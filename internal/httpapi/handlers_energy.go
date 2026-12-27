package httpapi

import "net/http"

// handleEnergyOverview 处理 GET /api/energy/overview。
func (s *Server) handleEnergyOverview(w http.ResponseWriter, r *http.Request) {
	overview, err := s.store.EnergyOverview(r.Context())
	if err != nil {
		s.fail(w, "energy overview", err)
		return
	}
	writeJSON(w, http.StatusOK, overview)
}
