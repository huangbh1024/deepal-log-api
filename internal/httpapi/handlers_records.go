package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/huangbh1024/deepal-log-api/internal/model"
)

// handleCreateRecord 处理 POST /api/records（「记一笔」保存）。
func (s *Server) handleCreateRecord(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	var input model.NewRecordInput
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&input); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			writeError(w, http.StatusRequestEntityTooLarge, codePayloadTooLarge, "请求体过大")
			return
		}
		writeError(w, http.StatusBadRequest, codeInvalidRequest, "请求体不是合法的 JSON")
		return
	}
	if message := input.Validate(); message != "" {
		writeError(w, http.StatusBadRequest, codeInvalidRequest, message)
		return
	}

	created, err := s.store.CreateRecord(r.Context(), input)
	if err != nil {
		s.fail(w, "create record", err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}
