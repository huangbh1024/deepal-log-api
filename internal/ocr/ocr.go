// Package ocr 提供「选图识别」的票据识别能力。
//
// 当前没有接入真实 OCR 引擎：DemoRecognizer 负责校验上传内容并确定性地返回
// deepal-log mock 里的三张示例票据之一，保证「记一笔 → 选图识别 → 回填表单」
// 流程可以端到端联调。接入真实服务时，只要替换 Recognizer 的实现即可。
package ocr

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
)

// Receipt 对应客户端 OcrReceiptSample 的 JSON 结构。
type Receipt struct {
	Title             string `json:"title"`
	Summary           string `json:"summary"`
	Station           string `json:"station"`
	KwhText           string `json:"kwhText"`
	CostText          string `json:"costText"`
	UnitPriceText     string `json:"unitPriceText"`
	ConfidencePercent int    `json:"confidencePercent"`
}

// Recognizer 是票据识别接口。
type Recognizer interface {
	Recognize(ctx context.Context, filename string, data []byte) (Receipt, error)
}

// Samples 与客户端 OcrReceiptSample.samples 的三张示例票据一致。
var Samples = []Receipt{
	{
		Title:             "已识别 · 极氪超充订单截图",
		Summary:           "南山科技园超充站 · 54.2 kWh · ¥68.40",
		Station:           "南山科技园超充站",
		KwhText:           "54.2",
		CostText:          "68.40",
		UnitPriceText:     "1.26",
		ConfidencePercent: 98,
	},
	{
		Title:             "已识别 · 特来电充电账单",
		Summary:           "特来电科技园站 · 42.6 kWh · ¥51.10",
		Station:           "特来电科技园站",
		KwhText:           "42.6",
		CostText:          "51.10",
		UnitPriceText:     "1.20",
		ConfidencePercent: 96,
	},
	{
		Title:             "已识别 · 万象城停车电子发票",
		Summary:           "万象城 B2 停车场 · 3小时 · ¥24.00",
		Station:           "万象城 B2 停车场",
		KwhText:           "0",
		CostText:          "24.00",
		UnitPriceText:     "0.00",
		ConfidencePercent: 95,
	},
}

// DemoRecognizer 按文件内容哈希稳定地选取一张示例票据：同一张图永远得到同一结果。
type DemoRecognizer struct{}

func (DemoRecognizer) Recognize(_ context.Context, _ string, data []byte) (Receipt, error) {
	digest := sha256.Sum256(data)
	index := int(binary.BigEndian.Uint32(digest[:4]) % uint32(len(Samples)))
	return Samples[index], nil
}
