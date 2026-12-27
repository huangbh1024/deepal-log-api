package httpapi

import "net/http"

// handleProfileOverview 处理 GET /api/profile/overview。
func (s *Server) handleProfileOverview(w http.ResponseWriter, r *http.Request) {
	overview, err := s.store.ProfileOverview(r.Context())
	if err != nil {
		s.fail(w, "profile overview", err)
		return
	}
	writeJSON(w, http.StatusOK, overview)
}
