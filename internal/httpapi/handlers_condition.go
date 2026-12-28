package httpapi

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/huangbh1024/deepal-log-api/internal/model"
)

// ingestKeyHeader 是 deepal-lsp 模块上报时带的共享密钥头，值与 DEEPAL_INGEST_KEY 一致。
const ingestKeyHeader = "X-Deepal-Log-Key"

// requireIngestKey 校验上报类接口的共享密钥；不通过时已经写好错误响应，调用方直接 return。
func (s *Server) requireIngestKey(w http.ResponseWriter, r *http.Request) bool {
	if s.ingestKey == "" {
		writeError(w, http.StatusServiceUnavailable, codeServiceUnavailable,
			"服务端未配置 DEEPAL_INGEST_KEY，暂不接收上报")
		return false
	}
	provided := strings.TrimSpace(r.Header.Get(ingestKeyHeader))
	if subtle.ConstantTimeCompare([]byte(provided), []byte(s.ingestKey)) != 1 {
		writeError(w, http.StatusUnauthorized, codeUnauthorized, "上报密钥不正确")
		return false
	}
	return true
}

// conditionPayload 是 POST /api/vehicle/condition 的请求体（见 deepal-lsp ConditionReporter）。
type conditionPayload struct {
	Soc        *float64        `json:"soc"`
	RangeKm    *float64        `json:"rangeKm"`
	OdometerKm *float64        `json:"odometerKm"`
	CarStatus  int             `json:"carStatus"`
	Lat        *float64        `json:"lat"`
	Lng        *float64        `json:"lng"`
	CapturedAt string          `json:"capturedAt"`
	Raw        json.RawMessage `json:"raw"`
}

// handleIngestCondition 处理 POST /api/vehicle/condition：接收模块上报的实时车况。
func (s *Server) handleIngestCondition(w http.ResponseWriter, r *http.Request) {
	if !s.requireIngestKey(w, r) {
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var payload conditionPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			writeError(w, http.StatusRequestEntityTooLarge, codePayloadTooLarge, "请求体过大")
			return
		}
		writeError(w, http.StatusBadRequest, codeInvalidRequest, "请求体不是合法的 JSON")
		return
	}
	if payload.Soc == nil || payload.RangeKm == nil || payload.OdometerKm == nil {
		writeError(w, http.StatusBadRequest, codeInvalidRequest, "soc / rangeKm / odometerKm 必填")
		return
	}

	capturedAt := time.Now().UTC()
	if raw := strings.TrimSpace(payload.CapturedAt); raw != "" {
		parsed, ok := parseCapturedAt(raw)
		if !ok {
			writeError(w, http.StatusBadRequest, codeInvalidRequest,
				"capturedAt 格式应为 YYYY-MM-DD HH:MM:SS 或 RFC3339")
			return
		}
		capturedAt = parsed
	}

	input := model.IngestConditionInput{
		Soc:        *payload.Soc,
		RangeKm:    *payload.RangeKm,
		OdometerKm: *payload.OdometerKm,
		CarStatus:  payload.CarStatus,
		Lat:        payload.Lat,
		Lng:        payload.Lng,
		CapturedAt: capturedAt,
		RawJSON:    string(payload.Raw),
		Source:     model.ConditionSourceModule,
	}
	// 顺带从 car_condition 原文里抠出 App 要展示的胎压 / 保养字段。
	input.FillDerived()
	if message := input.Validate(); message != "" {
		writeError(w, http.StatusBadRequest, codeInvalidRequest, message)
		return
	}

	saved, err := s.store.SaveVehicleCondition(r.Context(), input)
	if err != nil {
		s.fail(w, "save vehicle condition", err)
		return
	}
	writeJSON(w, http.StatusOK, saved)
}

// handleLatestCondition 处理 GET /api/vehicle/condition：最近一次上报的车况快照。
func (s *Server) handleLatestCondition(w http.ResponseWriter, r *http.Request) {
	condition, err := s.store.LatestVehicleCondition(r.Context())
	if err != nil {
		s.fail(w, "latest vehicle condition", err)
		return
	}
	writeJSON(w, http.StatusOK, condition)
}

// parseCapturedAt 解析模块上报的车上时间：App 给的是北京时间字符串 "2026-12-28 21:53:40"，
// 也接受 RFC3339。统一返回 UTC。
func parseCapturedAt(raw string) (time.Time, bool) {
	if parsed, err := time.ParseInLocation("2006-01-02 15:04:05", raw, cstZone); err == nil {
		return parsed.UTC(), true
	}
	if parsed, err := time.Parse(time.RFC3339, raw); err == nil {
		return parsed.UTC(), true
	}
	return time.Time{}, false
}

// cstZone 是车机 / App 给出的车上时间所在时区（UTC+8，无夏令时）。
var cstZone = time.FixedZone("CST", 8*60*60)
