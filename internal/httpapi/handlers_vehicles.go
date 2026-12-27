package httpapi

import "net/http"

// handleVehicles 处理 GET /api/vehicles。
func (s *Server) handleVehicles(w http.ResponseWriter, r *http.Request) {
	overview, err := s.store.Vehicles(r.Context())
	if err != nil {
		s.fail(w, "vehicles", err)
		return
	}
	writeJSON(w, http.StatusOK, overview)
}
