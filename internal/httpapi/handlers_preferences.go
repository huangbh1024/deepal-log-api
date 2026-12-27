package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/huangbh1024/deepal-log-api/internal/model"
)

// handleUpdatePreferences 处理 PATCH /api/profile/preferences。
func (s *Server) handleUpdatePreferences(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	var patch model.PreferencesPatch
	if err := json.NewDecoder(r.Body).Decode(&patch); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			writeError(w, http.StatusRequestEntityTooLarge, codePayloadTooLarge, "请求体过大")
			return
		}
		writeError(w, http.StatusBadRequest, codeInvalidRequest, "请求体不是合法的 JSON，三个开关字段都应为布尔值")
		return
	}
	if patch.AutoValleyRecognition == nil && patch.HighPriceAlert == nil && patch.OcrAutoClassify == nil {
		writeError(w, http.StatusBadRequest, codeInvalidRequest,
			"至少提供一个要修改的开关：autoValleyRecognition / highPriceAlert / ocrAutoClassify")
		return
	}

	preferences, err := s.store.UpdatePreferences(r.Context(), patch)
	if err != nil {
		s.fail(w, "update preferences", err)
		return
	}
	writeJSON(w, http.StatusOK, preferences)
}
