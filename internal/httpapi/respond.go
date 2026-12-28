package httpapi

import (
	"encoding/json"
	"net/http"
)

// 错误码：客户端按 code 做分支，message 直接展示给用户。
const (
	codeInvalidRequest     = "invalid_request"
	codeNotFound           = "not_found"
	codeMethodNotAllowed   = "method_not_allowed"
	codeUnauthorized       = "unauthorized"
	codePayloadTooLarge    = "payload_too_large"
	codeUnsupportedMedia   = "unsupported_media_type"
	codeServiceUnavailable = "service_unavailable"
	codeInternalError      = "internal_error"
)

// errorBody 是契约约定的统一错误体：{ "code": "…", "message": "…" }。
type errorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	encoder := json.NewEncoder(w)
	encoder.SetEscapeHTML(false)
	_ = encoder.Encode(payload)
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, errorBody{Code: code, Message: message})
}
