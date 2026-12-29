package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestWidgetPackListAndGet(t *testing.T) {
	handler := newTestHandler()

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/widget-packs", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("list status = %d, want 200", recorder.Code)
	}
	var list struct {
		Packs []struct {
			ID          string `json:"id"`
			Name        string `json:"name"`
			Version     int    `json:"version"`
			PackageName string `json:"packageName"`
		} `json:"packs"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &list); err != nil {
		t.Fatalf("list body: %v", err)
	}
	if len(list.Packs) != 1 || list.Packs[0].ID != "deepal" || list.Packs[0].PackageName != "deepal.com.cn.app" {
		t.Fatalf("unexpected pack list: %+v", list.Packs)
	}

	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/widget-packs/deepal", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("get status = %d, want 200", recorder.Code)
	}
	var pack struct {
		PackageName string `json:"packageName"`
		Providers   []struct {
			Role   string            `json:"role"`
			Fields map[string]string `json:"fields"`
		} `json:"providers"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &pack); err != nil {
		t.Fatalf("pack body: %v", err)
	}
	if pack.PackageName != "deepal.com.cn.app" {
		t.Fatalf("pack packageName = %q, want deepal.com.cn.app", pack.PackageName)
	}
	fields := map[string]string{}
	for _, provider := range pack.Providers {
		for key, viewID := range provider.Fields {
			fields[key] = viewID
		}
	}
	for key, want := range map[string]string{
		"rangeKm":     "tvWidgetPowerMileage",
		"yesterdayKm": "car_report_day_total_kilo",
	} {
		if fields[key] != want {
			t.Fatalf("pack field %s = %q, want %q", key, fields[key], want)
		}
	}

	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/widget-packs/nope", nil))
	if recorder.Code != http.StatusNotFound {
		t.Fatalf("unknown pack status = %d, want 404", recorder.Code)
	}
}

func TestWidgetReadingValidatesPayload(t *testing.T) {
	handler := newTestHandler()
	cases := []struct {
		name string
		body string
		want string
	}{
		{"missing batteryPercent", `{"rangeKm":343}`, "batteryPercent 必填"},
		{"soc out of range", `{"batteryPercent":101}`, "batteryPercent 必须在 0~100 之间"},
		{"negative range", `{"batteryPercent":50,"rangeKm":-1}`, "rangeKm 不能为负数"},
		{"bad capturedAt", `{"batteryPercent":50,"capturedAt":"22:16"}`, "capturedAt 需要 RFC3339 时间"},
		{"bad json", `{`, "请求体不是合法的 JSON"},
	}
	for _, tc := range cases {
		recorder := httptest.NewRecorder()
		request := httptest.NewRequest(http.MethodPost, "/api/vehicle/widget-reading", strings.NewReader(tc.body))
		request.Header.Set("Content-Type", "application/json")
		handler.ServeHTTP(recorder, request)
		if recorder.Code != http.StatusBadRequest {
			t.Fatalf("%s: status = %d, want 400 (%s)", tc.name, recorder.Code, recorder.Body.String())
		}
		var body errorBody
		if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil || body.Message != tc.want {
			t.Fatalf("%s: body = %s, want message %q", tc.name, recorder.Body.String(), tc.want)
		}
	}
}

func TestLspRoutesAreGone(t *testing.T) {
	handler := newTestHandler()
	for _, path := range []string{"/api/vehicle/condition", "/api/vehicle/credentials"} {
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, path, nil))
		if recorder.Code != http.StatusNotFound {
			t.Fatalf("POST %s status = %d, want 404", path, recorder.Code)
		}
	}
}
