package httpapi

import (
	"errors"
	"io"
	"net/http"
	"path/filepath"
	"strings"
)

const maxReceiptBytes = 10 << 20 // 10 MB 上限

// handleOcrReceipt 处理 POST /api/ocr/receipt：multipart/form-data，字段名 file。
func (s *Server) handleOcrReceipt(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxReceiptBytes+1<<20)
	if err := r.ParseMultipartForm(maxReceiptBytes); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) || strings.Contains(err.Error(), "request body too large") {
			writeError(w, http.StatusRequestEntityTooLarge, codePayloadTooLarge, "票据文件过大（上限 10 MB）")
			return
		}
		writeError(w, http.StatusBadRequest, codeInvalidRequest, "请使用 multipart/form-data 上传票据图片，字段名为 file")
		return
	}
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, codeInvalidRequest, "缺少 file 字段，请选择要识别的票据图片")
		return
	}
	defer file.Close()

	data, err := io.ReadAll(io.LimitReader(file, maxReceiptBytes+1))
	if err != nil {
		s.logger.Error("读取上传文件失败", "error", err)
		writeError(w, http.StatusBadRequest, codeInvalidRequest, "读取上传文件失败，请重试")
		return
	}
	if len(data) == 0 {
		writeError(w, http.StatusBadRequest, codeInvalidRequest, "上传的票据文件为空")
		return
	}
	if len(data) > maxReceiptBytes {
		writeError(w, http.StatusRequestEntityTooLarge, codePayloadTooLarge, "票据文件过大（上限 10 MB）")
		return
	}
	if !isReceiptImage(header.Filename, data) {
		writeError(w, http.StatusUnsupportedMediaType, codeUnsupportedMedia,
			"仅支持 JPG / PNG / WEBP / HEIC 格式的票据图片")
		return
	}

	receipt, err := s.ocr.Recognize(r.Context(), header.Filename, data)
	if err != nil {
		s.logger.Error("票据识别失败", "error", err)
		writeError(w, http.StatusInternalServerError, codeInternalError, "票据识别失败，请稍后重试")
		return
	}
	writeJSON(w, http.StatusOK, receipt)
}

func isReceiptImage(filename string, data []byte) bool {
	switch http.DetectContentType(data) {
	case "image/jpeg", "image/png", "image/webp":
		return true
	}
	switch strings.ToLower(filepath.Ext(filename)) {
	case ".heic", ".heif":
		return true
	}
	return false
}
