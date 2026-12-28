package httpapi

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/huangbh1024/deepal-log-api/internal/ocr"
)

func newTestHandler() http.Handler {
	return New(nil, ocr.DemoRecognizer{}, slog.New(slog.NewTextHandler(io.Discard, nil)), "")
}

func TestUnknownRouteReturnsJSONError(t *testing.T) {
	recorder := httptest.NewRecorder()
	newTestHandler().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/nope", nil))

	if recorder.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", recorder.Code)
	}
	var body errorBody
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatalf("响应不是合法 JSON: %v", err)
	}
	if body.Code != codeNotFound || body.Message == "" {
		t.Fatalf("unexpected error body: %+v", body)
	}
}

func TestMethodNotAllowedSetsAllowHeader(t *testing.T) {
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/api/energy/overview", nil)
	newTestHandler().ServeHTTP(recorder, request)

	if recorder.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want 405", recorder.Code)
	}
	if allow := recorder.Header().Get("Allow"); allow != "GET" {
		t.Fatalf("Allow = %q, want GET", allow)
	}
	var body errorBody
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil || body.Code != codeMethodNotAllowed {
		t.Fatalf("unexpected error body: %s", recorder.Body.String())
	}
}

func TestCORSPreflight(t *testing.T) {
	recorder := httptest.NewRecorder()
	newTestHandler().ServeHTTP(recorder, httptest.NewRequest(http.MethodOptions, "/api/energy/overview", nil))

	if recorder.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", recorder.Code)
	}
	if origin := recorder.Header().Get("Access-Control-Allow-Origin"); origin != "*" {
		t.Fatalf("Access-Control-Allow-Origin = %q", origin)
	}
}
