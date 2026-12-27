package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/huangbh1024/deepal-log-api/internal/model"
	"github.com/huangbh1024/deepal-log-api/internal/store"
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

// handleListRecords 处理 GET /api/records?page=&size=&month=&category=。
func (s *Server) handleListRecords(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	page := 1
	if raw := strings.TrimSpace(query.Get("page")); raw != "" {
		value, err := strconv.Atoi(raw)
		if err != nil || value < 1 {
			writeError(w, http.StatusBadRequest, codeInvalidRequest, "page 必须是从 1 开始的正整数")
			return
		}
		page = value
	}

	size := 20
	if raw := strings.TrimSpace(query.Get("size")); raw != "" {
		value, err := strconv.Atoi(raw)
		if err != nil || value < 1 || value > 100 {
			writeError(w, http.StatusBadRequest, codeInvalidRequest, "size 必须是 1~100 的整数")
			return
		}
		size = value
	}

	category := strings.TrimSpace(query.Get("category"))
	if category != "" {
		switch model.BillCategory(category) {
		case model.BillCategoryCharge, model.BillCategoryParking, model.BillCategoryMaintenance, model.BillCategoryOther:
		default:
			writeError(w, http.StatusBadRequest, codeInvalidRequest,
				"category 必须是 charge / parking / maintenance / other 之一")
			return
		}
	}

	var month *time.Time
	if raw := strings.TrimSpace(query.Get("month")); raw != "" {
		parsed, ok := parseMonthQuery(raw, time.Now())
		if !ok {
			writeError(w, http.StatusBadRequest, codeInvalidRequest, "month 参数格式应为 YYYY-MM，例如 2026-06")
			return
		}
		month = &parsed
	}

	result, err := s.store.ListRecords(r.Context(), store.RecordListQuery{
		Page: page, Size: size, Month: month, Category: category,
	})
	if err != nil {
		s.fail(w, "list records", err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}
