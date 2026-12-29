package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/huangbh1024/deepal-log-api/internal/model"
	"github.com/huangbh1024/deepal-log-api/internal/widgetpack"
)

// handleWidgetPacks 处理 GET /api/widget-packs：列出可下载的小组件适配包摘要。
func (s *Server) handleWidgetPacks(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"packs": widgetpack.List()})
}

// handleWidgetPack 处理 GET /api/widget-packs/{id}：原样下发适配包 JSON。
// 客户端拿到后按里面的 fields / guards 去读官方 App 小组件的 View 树。
func (s *Server) handleWidgetPack(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/widget-packs/")
	raw, ok := widgetpack.Get(id)
	if !ok {
		writeError(w, http.StatusNotFound, codeNotFound, "小组件适配包不存在")
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(raw)
}

// widgetReadingPayload 是 POST /api/vehicle/widget-reading 的请求体。
// capturedAt 缺省用服务端当前时间；客户端应把小组件的 HH:mm 补成完整时间再传。
type widgetReadingPayload struct {
	BatteryPercent         *float64 `json:"batteryPercent"`
	RangeKm                *float64 `json:"rangeKm"`
	StatusText             string   `json:"statusText"`
	YesterdayKm            *float64 `json:"yesterdayKm"`
	YesterdayKwhPer100Km   *float64 `json:"yesterdayKwhPer100Km"`
	YesterdayFuelLPer100Km *float64 `json:"yesterdayFuelLPer100Km"`
	CapturedAt             string   `json:"capturedAt"`
}

// handleSaveWidgetReading 处理 POST /api/vehicle/widget-reading：
// App 端 AppWidgetHost 读到官方小组件后，把解析好的读数送上来。
func (s *Server) handleSaveWidgetReading(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var payload widgetReadingPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			writeError(w, http.StatusRequestEntityTooLarge, codePayloadTooLarge, "请求体过大")
			return
		}
		writeError(w, http.StatusBadRequest, codeInvalidRequest, "请求体不是合法的 JSON")
		return
	}
	if payload.BatteryPercent == nil {
		writeError(w, http.StatusBadRequest, codeInvalidRequest, "batteryPercent 必填")
		return
	}

	capturedAt := time.Now().UTC()
	if raw := strings.TrimSpace(payload.CapturedAt); raw != "" {
		parsed, err := time.Parse(time.RFC3339, raw)
		if err != nil {
			writeError(w, http.StatusBadRequest, codeInvalidRequest, "capturedAt 需要 RFC3339 时间")
			return
		}
		capturedAt = parsed.UTC()
	}

	rangeKm := 0.0
	if payload.RangeKm != nil {
		rangeKm = *payload.RangeKm
	}
	input := model.WidgetReadingInput{
		BatteryPercent:         *payload.BatteryPercent,
		RangeKm:                rangeKm,
		StatusText:             strings.TrimSpace(payload.StatusText),
		YesterdayKm:            payload.YesterdayKm,
		YesterdayKwhPer100Km:   payload.YesterdayKwhPer100Km,
		YesterdayFuelLPer100Km: payload.YesterdayFuelLPer100Km,
		CapturedAt:             capturedAt,
	}
	if message := input.Validate(); message != "" {
		writeError(w, http.StatusBadRequest, codeInvalidRequest, message)
		return
	}

	saved, err := s.store.SaveWidgetReading(r.Context(), input)
	if err != nil {
		s.fail(w, "save widget reading", err)
		return
	}
	writeJSON(w, http.StatusOK, saved)
}

// handleLatestWidgetReading 处理 GET /api/vehicle/widget-reading：最近一条小组件读数。
func (s *Server) handleLatestWidgetReading(w http.ResponseWriter, r *http.Request) {
	reading, err := s.store.LatestWidgetReading(r.Context())
	if err != nil {
		s.fail(w, "latest widget reading", err)
		return
	}
	writeJSON(w, http.StatusOK, reading)
}
