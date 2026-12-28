package httpapi

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/huangbh1024/deepal-log-api/internal/ocr"
)

func newTestHandlerWithKey(key string) http.Handler {
	return New(nil, ocr.DemoRecognizer{}, slog.New(slog.NewTextHandler(io.Discard, nil)), key)
}

func postCondition(t *testing.T, handler http.Handler, key, body string) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequest(http.MethodPost, "/api/vehicle/condition", strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	if key != "" {
		request.Header.Set(ingestKeyHeader, key)
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder
}

func TestIngestConditionUnavailableWithoutConfiguredKey(t *testing.T) {
	recorder := postCondition(t, newTestHandlerWithKey(""), "anything", `{}`)

	if recorder.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", recorder.Code)
	}
	var body errorBody
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil || body.Code != codeServiceUnavailable {
		t.Fatalf("unexpected error body: %s", recorder.Body.String())
	}
}

func TestIngestConditionRejectsWrongKey(t *testing.T) {
	handler := newTestHandlerWithKey("s3cret")

	for _, key := range []string{"", "wrong", "s3cret-extra"} {
		recorder := postCondition(t, handler, key, `{"soc":80,"rangeKm":360,"odometerKm":5330.3}`)
		if recorder.Code != http.StatusUnauthorized {
			t.Fatalf("key=%q status = %d, want 401", key, recorder.Code)
		}
		var body errorBody
		if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil || body.Code != codeUnauthorized {
			t.Fatalf("key=%q unexpected error body: %s", key, recorder.Body.String())
		}
	}
}

func TestIngestConditionValidatesPayload(t *testing.T) {
	handler := newTestHandlerWithKey("s3cret")
	cases := map[string]string{
		"not json":         `not json`,
		"missing soc":      `{"rangeKm":360,"odometerKm":5330}`,
		"soc out of range": `{"soc":101,"rangeKm":360,"odometerKm":5330}`,
		"negative range":   `{"soc":80,"rangeKm":-1,"odometerKm":5330}`,
		"bad capturedAt":   `{"soc":80,"rangeKm":360,"odometerKm":5330,"capturedAt":"2026/12/28 21:53"}`,
	}
	for name, body := range cases {
		recorder := postCondition(t, handler, "s3cret", body)
		if recorder.Code != http.StatusBadRequest {
			t.Fatalf("%s: status = %d, want 400", name, recorder.Code)
		}
		var errBody errorBody
		if err := json.Unmarshal(recorder.Body.Bytes(), &errBody); err != nil || errBody.Code != codeInvalidRequest {
			t.Fatalf("%s: unexpected error body: %s", name, recorder.Body.String())
		}
	}
}

func TestParseCapturedAt(t *testing.T) {
	cst, ok := parseCapturedAt("2026-12-28 21:53:40")
	if !ok {
		t.Fatal("北京时间字符串应能解析")
	}
	if want := time.Date(2026, 12, 28, 13, 53, 40, 0, time.UTC); !cst.Equal(want) {
		t.Fatalf("capturedAt = %s, want %s", cst, want)
	}
	rfc, ok := parseCapturedAt("2026-12-28T13:53:40Z")
	if !ok || !rfc.Equal(cst) {
		t.Fatalf("RFC3339 capturedAt = %s (ok=%v), want %s", rfc, ok, cst)
	}
	if _, ok := parseCapturedAt("2026/12/28 21:53:40"); ok {
		t.Fatal("非法格式应返回 false")
	}
}

func TestSaveVehicleCredentialsRequiresKey(t *testing.T) {
	handler := newTestHandlerWithKey("s3cret")
	body := `{"vcsToken":"v","carId":"c","tboxDeviceId":"t","deviceId":"d"}`

	request := httptest.NewRequest(http.MethodPost, "/api/vehicle/credentials", strings.NewReader(body))
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("没带 key: status = %d, want 401", recorder.Code)
	}
}

func TestSaveVehicleCredentialsValidatesFields(t *testing.T) {
	handler := newTestHandlerWithKey("s3cret")
	request := httptest.NewRequest(http.MethodPost, "/api/vehicle/credentials",
		strings.NewReader(`{"vcsToken":"v","carId":"","tboxDeviceId":"t","deviceId":"d"}`))
	request.Header.Set(ingestKeyHeader, "s3cret")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", recorder.Code)
	}
	var errBody errorBody
	if err := json.Unmarshal(recorder.Body.Bytes(), &errBody); err != nil || errBody.Code != codeInvalidRequest {
		t.Fatalf("unexpected error body: %s", recorder.Body.String())
	}
}
