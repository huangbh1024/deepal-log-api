package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/huangbh1024/deepal-log-api/internal/model"
)

// handleSaveVehicleCredentials 处理 POST /api/vehicle/credentials：
// 上传服务端直连 VDP(MQTT) 轮询要用的凭据 —— 直接把 deepal-lsp 导出的 creds.json POST 过来就行
// （只取 vcsToken / carId / tboxDeviceId / deviceId，其它字段忽略）。
func (s *Server) handleSaveVehicleCredentials(w http.ResponseWriter, r *http.Request) {
	if !s.requireIngestKey(w, r) {
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var creds model.VehicleCredentials
	if err := json.NewDecoder(r.Body).Decode(&creds); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			writeError(w, http.StatusRequestEntityTooLarge, codePayloadTooLarge, "请求体过大")
			return
		}
		writeError(w, http.StatusBadRequest, codeInvalidRequest, "请求体不是合法的 JSON")
		return
	}
	if message := creds.Validate(); message != "" {
		writeError(w, http.StatusBadRequest, codeInvalidRequest, message)
		return
	}

	if err := s.store.SaveVehicleCredentials(r.Context(), creds); err != nil {
		s.fail(w, "save vehicle credentials", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
