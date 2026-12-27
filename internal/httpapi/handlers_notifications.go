package httpapi

import "net/http"

// handleNotifications 处理 GET /api/notifications。
func (s *Server) handleNotifications(w http.ResponseWriter, r *http.Request) {
	overview, err := s.store.Notifications(r.Context())
	if err != nil {
		s.fail(w, "notifications", err)
		return
	}
	writeJSON(w, http.StatusOK, overview)
}
